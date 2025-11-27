package database

import (
	"fmt"
	"os"

	"github.com/gocraft/dbr/v2"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func ConnectDB() (*dbr.Connection, error) {
	// Load .env (ignore kalau tidak ada, misalnya di production)
	// ==================================================
	_ = godotenv.Load()

	// Ambil konfigurasi dari environment
	// ==================================================
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "6969")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASS", "postgres")
	dbname := getEnv("DB_NAME", "go_fiber_clean_db")

	// Format DSN PostgreSQL
	// ==================================================
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable&TimeZone=Asia/Jakarta",
		user, password, host, port, dbname,
	)

	// Buka koneksi
	// ==================================================
	conn, err := dbr.Open("postgres", dsn, nil)
	if err != nil {
		return nil, fmt.Errorf("[x] failed to connect to PostgreSQL: %w", err)
	}

	// Tes koneksi
	// ==================================================
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("[x] failed to ping database: %w", err)
	}

	fmt.Println("[v] Connected to PostgreSQL database (using dbr)")
	return conn, nil
}

// getEnv membaca env variable, dan fallback ke default kalau tidak ada.
// ==================================================
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
