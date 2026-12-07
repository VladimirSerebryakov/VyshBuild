package postgres

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"homework3/internal/analyze/model"

	"github.com/jackc/pgx/v5/pgconn"
)

func repositoryError(action string, err error) error {
	if databaseUnavailable(err) {
		return fmt.Errorf("%s: %w: %w", action, model.ErrUnavailable, err)
	}
	return fmt.Errorf("%s: %w", action, err)
}

func databaseUnavailable(err error) bool {
	var connectError *pgconn.ConnectError
	var networkError *net.OpError
	var postgresError *pgconn.PgError
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		errors.As(err, &connectError) || errors.As(err, &networkError) {
		return true
	}
	if errors.As(err, &postgresError) {
		return strings.HasPrefix(postgresError.Code, "08") ||
			strings.HasPrefix(postgresError.Code, "53") ||
			strings.HasPrefix(postgresError.Code, "57")
	}
	return false
}
