package reviewer

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Result struct {
	Success bool
	Message string
}

func Review(ctx context.Context, dsn string, ddl string) (Result, error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return Result{}, fmt.Errorf("connection failed: %w", err)
	}
	defer conn.Close(ctx)

	tx, err := conn.Begin(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("begin transaction failed: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, ddl)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			msg := fmt.Sprintf("ERROR: %s (SQLSTATE %s)", pgErr.Message, pgErr.Code)
			if pgErr.Position > 0 {
				msg += fmt.Sprintf("\n  Position: %d", pgErr.Position)
			}
			if pgErr.Detail != "" {
				msg += fmt.Sprintf("\n  Detail: %s", pgErr.Detail)
			}
			if pgErr.Hint != "" {
				msg += fmt.Sprintf("\n  Hint: %s", pgErr.Hint)
			}
			return Result{Success: false, Message: msg}, nil
		}
		return Result{}, fmt.Errorf("exec failed: %w", err)
	}

	if err := tx.Rollback(ctx); err != nil {
		return Result{}, fmt.Errorf("rollback failed: %w", err)
	}

	return Result{Success: true, Message: "DDL executed successfully (rolled back)"}, nil
}
