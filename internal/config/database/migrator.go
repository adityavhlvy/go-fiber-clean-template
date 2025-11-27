package database

import (
	"embed"
	"fmt"

	"github.com/gocraft/dbr/v2"
	"github.com/pressly/goose/v3"
)

//go:embed migration/*.sql
var embedMigrations embed.FS

func RunMigrations(conn *dbr.Connection) error {
	// Set dialect
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}

	// Set base FS
	goose.SetBaseFS(embedMigrations)

	// Run migrations
	if err := goose.Up(conn.DB, "migration"); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	fmt.Println("[v] Database migrations applied successfully")
	return nil
}
