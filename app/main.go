package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

type App struct {
	DB *pgxpool.Pool
}

type Message struct {
	ID      int64  `json:"id"`
	Content string `json:"content"`
}

var requestCount atomic.Int64

func (a *App) homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Request received:", r.URL.Path)
	requestCount.Add(1)
	fmt.Fprintf(w, "Hello! My KEDA demo application is running!\nTotal requests: %d\n", requestCount.Load())
}

func (a *App) metricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "app_requests_total %d\n", requestCount.Load())
}

func main() {
	startupCtx, cancelStartup := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)
	defer cancelStartup()

	pool, err := newDatabasePoolWithRetry(startupCtx)
	if err != nil {
		fmt.Println("Could not connect to database:", err)
		return
	}

	fmt.Println("Connected to PostgreSQL!")
	defer pool.Close()

	app := &App{DB: pool}

	telemetryShutdown, err := initTelemetry(context.Background())
	if err != nil {
		fmt.Println("Failed to initialize telemetry:", err)
		return
	}

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := telemetryShutdown(shutdownCtx); err != nil {
			fmt.Println("Telemetry shutdown error:", err)
		}
	}()

	// Create a dedicated HTTP router.
	mux := http.NewServeMux()

	mux.HandleFunc("/", app.homeHandler)
	mux.HandleFunc("/metrics", app.metricsHandler)
	mux.HandleFunc("POST /messages", app.createMessageHandler)
	mux.HandleFunc("GET /messages", app.getMessagesHandler)

	// Create an HTTP server with a header timeout.
	server := &http.Server{
		Addr:              ":8080",
		Handler:           otelhttp.NewHandler(mux, "reliability-demo"),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Listen for termination signals.
	shutdownSignal, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)

	// Start the HTTP server in a separate goroutine.
	go func() {
		fmt.Println("Server listening on port 8080")
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			fmt.Println("HTTP server error:", err)
		}

	case <-shutdownSignal.Done():
		fmt.Println("Shutdown signal received!")

		// Give active requests up to 10 seconds to finish.
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			fmt.Println("Graceful shutdown failed:", err)

			// Force-close connections if the deadline expires.
			if closeErr := server.Close(); closeErr != nil {
				fmt.Println("Server close error:", closeErr)
			}
		}

		// Wait for the HTTP server to finish.
		if err := <-serverErrors; !errors.Is(err, http.ErrServerClosed) {
			fmt.Println("HTTP server error:", err)
		}
	}

	fmt.Println("Application stopped.")
}

func (a *App) createMessageHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests.
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the incoming JSON.
	var message Message
	if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Reject empty or whitespace-only messages.
	message.Content = strings.TrimSpace(message.Content)
	if message.Content == "" {
		http.Error(w, "Message content cannot be empty", http.StatusBadRequest)
		return
	}

	// Check database availability.
	if a.DB == nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}

	// Insert the message and retrieve its generated ID.
	dbCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	queryCtx, span := startDatabaseSpan(dbCtx, "INSERT")
	defer span.End()

	err := a.DB.QueryRow(
		queryCtx,
		`INSERT INTO messages (content) VALUES ($1) RETURNING id`,
		message.Content,
	).Scan(&message.ID)

	if err != nil {
		recordDatabaseError(span, err)

		fmt.Println("Failed to save message:", err)

		if isDatabaseUnavailable(err) {
			http.Error(w, "Database temporarily unavailable", http.StatusServiceUnavailable)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}

		return
	}

	// Return the created message as JSON.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(message)
}
func (a *App) getMessagesHandler(w http.ResponseWriter, r *http.Request) {
	// Parse pagination parameters.
	limit := 20
	offset := 0

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 {
			http.Error(w, "Invalid limit", http.StatusBadRequest)
			return
		}
		limit = parsed
	}

	if value := r.URL.Query().Get("offset"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			http.Error(w, "Invalid offset", http.StatusBadRequest)
			return
		}
		offset = parsed
	}

	// Prevent excessively large responses.
	if limit > 100 {
		limit = 100
	}

	// Check database availability.
	if a.DB == nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}

	// Retrieve messages from PostgreSQL.
	dbCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	queryCtx, span := startDatabaseSpan(dbCtx, "SELECT")
	defer span.End()

	rows, err := a.DB.Query(
		queryCtx,
		`SELECT id, content FROM messages
     ORDER BY id DESC
     LIMIT $1 OFFSET $2`,
		limit,
		offset,
	)

	if err != nil {
		recordDatabaseError(span, err)
		fmt.Println("Failed to retrieve messages:", err)

		if isDatabaseUnavailable(err) {
			http.Error(w, "Database temporarily unavailable", http.StatusServiceUnavailable)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}

		return
	}

	defer rows.Close()

	messages := make([]Message, 0)

	for rows.Next() {
		var message Message

		if err := rows.Scan(&message.ID, &message.Content); err != nil {
			recordDatabaseError(span, err)
			fmt.Println("Failed to scan message:", err)
			http.Error(w, "Failed to read messages", http.StatusInternalServerError)
			return
		}

		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		fmt.Println("Failed to retrieve messages:", err)
		recordDatabaseError(span, err)

		if isDatabaseUnavailable(err) {
			http.Error(w, "Database temporarily unavailable", http.StatusServiceUnavailable)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}

		return
	}

	// Return messages as JSON.
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

func isDatabaseUnavailable(err error) bool {
	// Check whether the error is a PostgreSQL server error.
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "57P01", "57P02", "57P03", "53300":
			return true
		default:
			return false
		}
	}

	// Network errors and context deadlines may indicate
	// that the database is temporarily unavailable.
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	return false
}
