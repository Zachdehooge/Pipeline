package upstream

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	go_ora "github.com/sijms/go-ora/v2"
)

/*
	Handles processing of requests from the middleware before sending to the middleware again

	Will process request coming in from the backend before sending it back to the middleware to be processed back to client)
*/

// TODO: Need to determine what to send to the middleware application after getting the request from Middleware (Paying a balance, Getting money deposited into account, etc and then processing that request before sending back to Middleware)

// Open connects to Oracle using the DB_HOST, DB_PORT, DB_SERVICE, DB_USER and
// DB_PASSWORD environment variables. The caller closes the returned pool.
func Open(ctx context.Context) (*sql.DB, error) {
	for _, name := range []string{"DB_HOST", "DB_PORT", "DB_SERVICE", "DB_USER", "DB_PASSWORD"} {
		if os.Getenv(name) == "" {
			return nil, fmt.Errorf("environment variable %s is not set", name)
		}
	}
	port, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %w", err)
	}
	dsn := go_ora.BuildUrl(os.Getenv("DB_HOST"), port, os.Getenv("DB_SERVICE"),
		os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), nil)

	db, err := sql.Open("oracle", dsn)
	if err != nil {
		return nil, fmt.Errorf("open oracle: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to oracle: %w", err)
	}
	slog.Info("connected to Oracle")
	return db, nil
}

// InitBackendTable creates the BACKEND table if it does not exist.
func InitBackendTable(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS backend (
		id   NUMBER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		name VARCHAR2(100) NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("create backend table: %w", err)
	}
	return nil
}

// AddEntry inserts a row into the BACKEND table.
func AddEntry(ctx context.Context, db *sql.DB, name string) error {
	// Oracle placeholders are :1, :2 rather than ?.
	if _, err := db.ExecContext(ctx, `INSERT INTO backend (name) VALUES (:1)`, name); err != nil {
		return fmt.Errorf("insert backend entry: %w", err)
	}
	return nil
}
