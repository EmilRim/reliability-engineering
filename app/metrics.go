package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	metricsRegistry = prometheus.NewRegistry()

	httpRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_http_requests_total",
			Help: "Total number of HTTP requests handled by the application.",
		},
		[]string{"method", "route", "status_code"},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds.",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		},
		[]string{"method", "route"},
	)
)

func init() {
	metricsRegistry.MustRegister(httpRequests, httpRequestDuration)
}

// metricsHandler exposes application metrics in Prometheus format.
func metricsHandler(w http.ResponseWriter, r *http.Request) {
	handler := promhttp.HandlerFor(
		metricsRegistry,
		promhttp.HandlerOpts{},
	)
	handler.ServeHTTP(w, r)
}

// statusRecorder captures the HTTP response status code.
type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(code int) {
	if r.statusCode != 0 {
		return
	}

	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(data []byte) (int, error) {
	if r.statusCode == 0 {
		r.WriteHeader(http.StatusOK)
	}

	return r.ResponseWriter.Write(data)
}

// routeLabel converts request paths into a small set of stable labels.
func routeLabel(r *http.Request) string {
	switch r.URL.Path {
	case "/":
		return "/"
	case "/messages":
		return "/messages"
	default:
		return "other"
	}
}

// methodLabel limits HTTP method labels to a known set.
func methodLabel(method string) string {
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodHead,
		http.MethodOptions:
		return method
	default:
		return "OTHER"
	}
}

// metricsMiddleware records HTTP traffic and request duration.
func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Do not count Prometheus scraping as application traffic.
		if r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()

		recorder := &statusRecorder{
			ResponseWriter: w,
		}

		next.ServeHTTP(recorder, r)

		status := recorder.statusCode
		if status == 0 {
			status = http.StatusOK
		}

		method := methodLabel(r.Method)
		route := routeLabel(r)
		statusCode := strconv.Itoa(status)

		httpRequests.WithLabelValues(
			method,
			route,
			statusCode,
		).Inc()

		httpRequestDuration.WithLabelValues(
			method,
			route,
		).Observe(time.Since(start).Seconds())
	})
}
