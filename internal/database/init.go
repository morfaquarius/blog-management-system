package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Config содержит параметры подключения PostgreSQL
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// NewPostgresDB открывает пул соединения и задаёт ему правила
func NewPostgresDB(ctx context.Context, cfg Config) (*sql.DB, error) {
	cleanCfg := cfg
	cleanCfg.Host = strings.TrimSpace(cfg.Host)
	cleanCfg.User = strings.TrimSpace(cfg.User)
	cleanCfg.DBName = strings.TrimSpace(cfg.DBName)
	cleanCfg.SSLMode = strings.TrimSpace(cfg.SSLMode)

	if cleanCfg.Host == "" {
		return nil, errors.New("db host is empty")
	}
	if cleanCfg.Port < 1 || cleanCfg.Port > 65535 {
		return nil, errors.New("db port is wrong")
	}
	if cleanCfg.User == "" {
		return nil, errors.New("db user is empty")
	}
	if cleanCfg.DBName == "" {
		return nil, errors.New("db name is empty")
	}
	if strings.HasPrefix(cleanCfg.DBName, "/") {
		return nil, errors.New("db name must not start with slash")
	}
	if cleanCfg.SSLMode == "" {
		return nil, errors.New("db sslmode is empty")
	}

	db, err := sql.Open("pgx", GetDSN(cleanCfg))
	if err != nil {
		return nil, fmt.Errorf("open postgres pool: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if ctx == nil {
		ctx = context.Background()
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		pingErr := fmt.Errorf("ping postgres: %w", err)
		if closeErr := db.Close(); closeErr != nil {
			return nil, errors.Join(pingErr, fmt.Errorf("close postgres pool: %w", closeErr))
		}
		return nil, pingErr
	}
	log.Println("Connected to PostgreSQL database")
	return db, nil
}

// GetDSN собирает DSN из Config
func GetDSN(cfg Config) string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:   cfg.DBName,
	}
	query := u.Query()
	query.Set("sslmode", cfg.SSLMode)
	u.RawQuery = query.Encode()
	return u.String()
}

// Close безопасно закрывает пул
func Close(db *sql.DB) error {
	if db == nil {
		return nil
	}
	err := db.Close()
	if err != nil {
		return err
	}
	log.Println("Database connection closed")
	return nil
}
