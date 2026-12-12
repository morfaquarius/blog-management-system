package database

import (
	"context"
	"database/sql"
	"net/url"
	"testing"
)

func TestGetDSN(t *testing.T) {
	t.Run("normal dsn", func(t *testing.T) {
		cfg := Config{
			Host:     "localhost",
			Port:     5432,
			User:     "blog_user",
			Password: "blog_dev_pass_9842",
			DBName:   "blog_db",
			SSLMode:  "disable",
		}

		got := GetDSN(cfg)
		want := "postgres://blog_user:blog_dev_pass_9842@localhost:5432/blog_db?sslmode=disable"

		if got != want {
			t.Fatalf("GetDSN() = %q, want %q", got, want)
		}
	})
	t.Run("special chars in password", func(t *testing.T) {
		cfg := Config{
			Host:     "localhost",
			Port:     5432,
			User:     "blog_user",
			Password: "password&(*^)@)&*^",
			DBName:   "blog_db",
			SSLMode:  "disable",
		}

		got := GetDSN(cfg)
		want := "password&(*^)@)&*^"

		parsed, err := url.Parse(got)
		if err != nil {
			t.Fatalf("url.Parse(%q) error: %v", got, err)
		}

		gotPassword, ok := parsed.User.Password()
		if !ok {
			t.Fatalf("no password set")
		}

		if gotPassword != want {
			t.Fatalf("GetDSN() = %q, want %q", gotPassword, want)
		}
	})
}

func TestNewPostgresDB(t *testing.T) {
	baseCfg := Config{
		Host:     "localhost",
		Port:     5432,
		User:     "blog_user",
		Password: "secret",
		DBName:   "blog_db",
		SSLMode:  "disable",
	}

	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{
			name: "empty host",
			mutate: func(c *Config) {
				c.Host = ""
			},
		},
		{
			name: "host from spaces",
			mutate: func(c *Config) {
				c.Host = "   "
			},
		},
		{
			name: "port zero",
			mutate: func(c *Config) {
				c.Port = 0
			},
		},
		{
			name: "negative port",
			mutate: func(c *Config) {
				c.Port = -1
			},
		},
		{
			name: "port exceeds maximum",
			mutate: func(c *Config) {
				c.Port = 70000
			},
		},
		{
			name: "empty user",
			mutate: func(c *Config) {
				c.User = ""
			},
		},
		{
			name: "empty dbname",
			mutate: func(c *Config) {
				c.DBName = ""
			},
		},
		{
			name: "dbname with a leading slash",
			mutate: func(c *Config) {
				c.DBName = "/blog_db"
			},
		},
		{
			name: "dbname with a slash only",
			mutate: func(c *Config) {
				c.DBName = "/"
			},
		},
		{
			name: "empty sslmode",
			mutate: func(c *Config) {
				c.SSLMode = ""
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := baseCfg
			if tc.mutate != nil {
				tc.mutate(&cfg)
			}

			db, err := NewPostgresDB(context.Background(), cfg)
			if err == nil {
				t.Fatalf("NewPostgresDB() error = nil, want validation error, case: %s", tc.name)
			}
			if db != nil {
				_ = db.Close()
				t.Fatalf("NewPostgresDB() db = %v, want nil on validation error, case: %s", db, tc.name)
			}
		})
	}
}

func TestClose(t *testing.T) {
	t.Run("nil pool", func(t *testing.T) {
		err := Close(nil)
		if err != nil {
			t.Fatalf("Close() = %v, want nil", err)
		}
	})

	t.Run("open pool", func(t *testing.T) {
		db, errSqlOpen := sql.Open("pgx", "postgres://blog_user:secret@localhost:5432/blog_db?sslmode=disable")
		if errSqlOpen != nil {
			t.Fatalf("sql.Open() error = %v", errSqlOpen)
		}
		err := Close(db)
		if err != nil {
			t.Fatalf("Close() error = %v, want nil", err)
		}
	})
}
