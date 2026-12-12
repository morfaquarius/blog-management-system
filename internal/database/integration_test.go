package database

import (
	"context"
	"flag"
	"testing"
)

var runIntegration = flag.Bool("integration", false, "run integration tests")

func TestNewPostgresDB_Integration(t *testing.T) {
	if !*runIntegration {
		t.Skip("integration test requires -integration flag")
	}

	cfg := Config{
		Host:     "localhost",
		Port:     5432,
		User:     "blog_user",
		Password: "blog_dev_pass_9842",
		DBName:   "blog_db",
		SSLMode:  "disable",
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
