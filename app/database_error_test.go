package main

import (
	"context"
	"net"
	"syscall"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsDatabaseUnavailable(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name: "PostgreSQL unavailable",
			err: &pgconn.PgError{
				Code: "57P03",
			},
			expected: true,
		},
		{
			name: "Too many connections",
			err: &pgconn.PgError{
				Code: "53300",
			},
			expected: true,
		},
		{
			name: "SQL syntax error",
			err: &pgconn.PgError{
				Code: "42601",
			},
			expected: false,
		},
		{
			name: "Connection refused",
			err: &net.OpError{
				Op:  "dial",
				Net: "tcp",
				Err: syscall.ECONNREFUSED,
			},
			expected: true,
		},
		{
			name:     "Query timeout",
			err:      context.DeadlineExceeded,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isDatabaseUnavailable(tt.err)

			if got != tt.expected {
				t.Errorf(
					"expected %v, got %v",
					tt.expected,
					got,
				)
			}
		})
	}
}
