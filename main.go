// Trigger build to generate templates.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	gowebly "github.com/gowebly/helpers"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Set the JWT key from the environment variable.
	setJWTKey()

	// Create a new context.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create a channel to listen for OS signals.
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	// Create a new database connection pool.
	var db *pgxpool.Pool
	var err error

	// Retry connecting to the database a few times.
	const maxRetries = 5
	const retryDelay = 5 * time.Second

	for i := 0; i < maxRetries; i++ {
		db, err = pgxpool.New(ctx, fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			gowebly.Getenv("DB_HOST", "$DB_HOST"),
			gowebly.Getenv("DB_PORT", "$DB_PORT"),
			gowebly.Getenv("DB_USER", "$DB_USER"),
			gowebly.Getenv("DB_PASSWORD", "$DB_PASSWORD"),
			gowebly.Getenv("DB_NAME", "$DB_NAME"),
		))
		if err == nil {
			// Ping the database to verify the connection.
			if err = db.Ping(ctx); err == nil {
				slog.Info("Successfully connected to the database.")
				break
			}
		}
		slog.Warn("Failed to connect to database. Retrying...", "attempt", i+1, "details", err.Error())
		time.Sleep(retryDelay)
	}

	if err != nil {
		slog.Error("Failed to connect to database after several retries.", "details", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	// Create a new server instance.
	dbWrapper := NewPgxPoolWrapper(db)
	server := runServer(dbWrapper)

	// Goroutine to listen for OS signals.
	go func() {
		<-c
		slog.Info("Gracefully shutting down server...")
		_ = server.Shutdown(ctx)
		cancel()
	}()

	// Start the server.
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("Failed to start server!", "details", err.Error())
		os.Exit(1)
	}

	<-ctx.Done()
	slog.Info("Server has been shut down.")
}
