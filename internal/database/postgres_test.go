
package database

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"articlesvc-kd7/internal/config"

	"github.com/joho/godotenv"
)

func TestDatabaseConnection(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("Failed to get test file location")
	}

	projectRoot := filepath.Join(filepath.Dir(filename), "../..")
	envPath := filepath.Join(projectRoot, ".env")

	env, err := godotenv.Read(envPath)
	if err != nil {
		t.Fatalf("Failed to read .env file: %v", err)
	}

	cfg := &config.Config{
		AppPort:    env["APP_PORT"],
		DBHost:     env["DB_HOST"],
		DBPort:     env["DB_PORT"],
		DBUser:     env["DB_USER"],
		DBPassword: env["DB_PASSWORD"],
		DBName:     env["DB_NAME"],
		DBSSLMode:  env["DB_SSLMODE"],
	}

	db, err := Connect(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var dbName string

	err = db.QueryRowContext(ctx, "SELECT current_database()").Scan(&dbName)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}

	if dbName != cfg.DBName {
		t.Errorf("Expected database %q, got %q", cfg.DBName, dbName)
	}

	t.Logf("Successfully connected to database: %s", dbName)
}
