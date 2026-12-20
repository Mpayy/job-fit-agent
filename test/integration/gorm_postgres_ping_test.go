//go:build integration

package integration_test

import (
	"context"
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestGormPostgresPing(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dsn := os.Getenv("DB_DSN")
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		t.Fatalf("gagal membuka gorm postgres: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("gagal mengambil *sql.DB dari gorm: %v", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.PingContext(ctx); err != nil {
		t.Fatalf("postgres ping gagal: %v", err)
	}
}
