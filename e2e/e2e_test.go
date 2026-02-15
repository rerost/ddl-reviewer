package e2e_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/rerost/ddl-reviewer/reviewer"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func setupPostgres(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	container, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
	)
	if err != nil {
		t.Fatalf("failed to start postgres container: %v", err)
	}
	t.Cleanup(func() {
		if err := container.Terminate(ctx); err != nil {
			t.Logf("failed to terminate container: %v", err)
		}
	})

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	return dsn
}

func TestValidDDL(t *testing.T) {
	dsn := setupPostgres(t)
	ddl, err := os.ReadFile("testdata/valid.sql")
	if err != nil {
		t.Fatalf("failed to read testdata: %v", err)
	}

	result, err := reviewer.Review(context.Background(), dsn, string(ddl))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success, got failure: %s", result.Message)
	}
}

func TestInvalidDDL(t *testing.T) {
	dsn := setupPostgres(t)
	ddl, err := os.ReadFile("testdata/invalid.sql")
	if err != nil {
		t.Fatalf("failed to read testdata: %v", err)
	}

	result, err := reviewer.Review(context.Background(), dsn, string(ddl))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Success {
		t.Error("expected failure, got success")
	}
	if !strings.Contains(result.Message, "SQLSTATE") {
		t.Errorf("expected SQLSTATE in message, got: %s", result.Message)
	}
	if !strings.Contains(result.Message, "42601") {
		t.Errorf("expected syntax error SQLSTATE 42601, got: %s", result.Message)
	}
}

func TestMultiStatement(t *testing.T) {
	dsn := setupPostgres(t)
	ddl, err := os.ReadFile("testdata/multi_statement.sql")
	if err != nil {
		t.Fatalf("failed to read testdata: %v", err)
	}

	result, err := reviewer.Review(context.Background(), dsn, string(ddl))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success, got failure: %s", result.Message)
	}
}

func TestRollbackVerification(t *testing.T) {
	dsn := setupPostgres(t)

	ddl := "CREATE TABLE rollback_test (id SERIAL PRIMARY KEY);"
	result, err := reviewer.Review(context.Background(), dsn, ddl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success, got failure: %s", result.Message)
	}

	// Verify the table does not exist after review
	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close(context.Background())

	var exists bool
	err = conn.QueryRow(context.Background(),
		"SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'rollback_test')").Scan(&exists)
	if err != nil {
		t.Fatalf("failed to query: %v", err)
	}
	if exists {
		t.Error("table 'rollback_test' should not exist after rollback")
	}
}

func TestAlterNonExistentTable(t *testing.T) {
	dsn := setupPostgres(t)

	ddl := "ALTER TABLE non_existent_table ADD COLUMN name TEXT;"
	result, err := reviewer.Review(context.Background(), dsn, ddl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Success {
		t.Error("expected failure, got success")
	}
	if !strings.Contains(result.Message, "non_existent_table") {
		t.Errorf("expected table name in message, got: %s", result.Message)
	}
}
