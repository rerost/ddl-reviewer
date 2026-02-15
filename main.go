package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/rerost/ddl-reviewer/reviewer"
)

func main() {
	os.Exit(run())
}

func run() int {
	dsn := flag.String("dsn", "", "PostgreSQL connection string (default: $DATABASE_URL)")
	flag.Parse()

	if *dsn == "" {
		*dsn = os.Getenv("DATABASE_URL")
	}
	if *dsn == "" {
		fmt.Fprintln(os.Stderr, "Error: DSN is required (use --dsn or set DATABASE_URL)")
		return 2
	}

	ddl, err := readInput(flag.Args())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		return 2
	}

	result, err := reviewer.Review(context.Background(), *dsn, ddl)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		return 2
	}

	if result.Success {
		fmt.Printf("OK: %s\n", result.Message)
		return 0
	}

	fmt.Printf("FAIL: %s\n", result.Message)
	return 1
}

func readInput(args []string) (string, error) {
	if len(args) > 0 {
		data, err := os.ReadFile(args[0])
		if err != nil {
			return "", fmt.Errorf("failed to read file: %w", err)
		}
		return string(data), nil
	}

	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		return "", fmt.Errorf("no input: provide a .sql file as argument or pipe via stdin")
	}

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", fmt.Errorf("failed to read stdin: %w", err)
	}
	return string(data), nil
}
