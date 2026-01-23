package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func Init(ctx context.Context) error {
	dbHost := os.Getenv("NOTEPAD_DB_HOST")
	dbPort := os.Getenv("NOTEPAD_DB_PORT")
	dbUser := os.Getenv("NOTEPAD_DB_USER")
	dbPassword := os.Getenv("NOTEPAD_DB_PASSWORD")
	dbName := os.Getenv("NOTEPAD_DB_NAME")
	sslMode := os.Getenv("NOTEPAD_DB_SSLMODE")

	if dbPassword == "" {
		return fmt.Errorf("NOTEPAD_DB_PASSWORD é obrigatória")
	}

	databaseURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		dbUser, dbPassword, dbHost, dbPort, dbName, sslMode,
	)

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return fmt.Errorf("erro ao fazer parse da config: %w", err)
	}

	// Configurações do pool
	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = 5 * time.Minute
	config.MaxConnIdleTime = 1 * time.Minute
	config.HealthCheckPeriod = 1 * time.Minute

	Pool, err = pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("erro ao criar pool: %w", err)
	}

	if err = Pool.Ping(ctx); err != nil {
		return fmt.Errorf("erro ao fazer ping no database: %w", err)
	}

	fmt.Printf("✅ Database connected: %s@%s:%s/%s (ssl=%s)\n",
		dbUser, dbHost, dbPort, dbName, sslMode)

	return nil
}

func Close() {
	if Pool != nil {
		Pool.Close()
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
