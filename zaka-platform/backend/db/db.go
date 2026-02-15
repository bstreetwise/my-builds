package db

import (
	"fmt"
	"log"

	"github.com/satsinaction/escrow-platform/config"
	"github.com/satsinaction/escrow-platform/pkg/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Connected to PostgreSQL")

	// Run migrations
	if err := RunMigrations(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return db, nil
}

func RunMigrations(db *gorm.DB) error {
	log.Println("Running database migrations...")

	// Auto-migrate all models
	if err := db.AutoMigrate(
		&models.User{},
		&models.Trade{},
		&models.HTLC{},
		&models.Dispute{},
	); err != nil {
		return fmt.Errorf("auto-migration failed: %w", err)
	}

	// Create indexes for common queries
	if err := createIndexes(db); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	log.Println("Migrations completed successfully")
	return nil
}

func createIndexes(db *gorm.DB) error {
	indexes := []struct {
		table   string
		columns string
		name    string
	}{
		{"trades", "buyer_id, seller_id", "idx_trades_participants"},
		{"trades", "status", "idx_trades_status"},
		{"trades", "invoice_hash", "idx_trades_invoice_hash"},
		{"trades", "created_at", "idx_trades_created_at"},
		{"users", "telegram_id", "idx_users_telegram_id"},
		{"users", "trust_level", "idx_users_trust_level"},
		{"htlcs", "trade_id", "idx_htlcs_trade_id"},
		{"htlcs", "payment_hash", "idx_htlcs_payment_hash"},
		{"htlcs", "status", "idx_htlcs_status"},
		{"disputes", "trade_id", "idx_disputes_trade_id"},
		{"disputes", "status", "idx_disputes_status"},
	}

	for _, idx := range indexes {
		if err := db.Exec(fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s (%s)", idx.name, idx.table, idx.columns)).Error; err != nil {
			return fmt.Errorf("failed to create index %s: %w", idx.name, err)
		}
	}

	log.Println("Indexes created successfully")
	return nil
}
