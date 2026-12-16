package database

import (
	"context"
	"flag"
	"os"
	"strconv"
	"testing"
)

var runIntegration = flag.Bool("integration", false, "run integration tests")

func TestNewPostgresDB_Integration(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	requiredEnv := []string{
		"DB_HOST",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_SSLMODE",
	}

	for _, key := range requiredEnv {
		if os.Getenv(key) == "" {
			t.Fatalf("required environment variable %s is not set", key)
		}
	}

	if os.Getenv("DB_NAME") != "blog_test_db" {
		t.Fatalf("integration tests must use blog_test_db")
	}

	port, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil {
		t.Fatalf("invalid DB_PORT: %v", err)
	}

	cfg := Config{
		Host:     os.Getenv("DB_HOST"),
		Port:     port,
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		DBName:   os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
	}

	ctx := context.Background()

	db, err := NewPostgresDB(ctx, cfg)
	if err != nil {
		t.Fatalf("NewPostgresDB() error = %v", err)
	}
	defer Close(db)

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("db.PingContext() error = %v", err)
	}
}
