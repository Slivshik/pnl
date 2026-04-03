package database

import (
	"github.com/litexray/panel/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Init(dbPath string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}

	// Enable WAL mode for better performance
	db.Exec("PRAGMA journal_mode=WAL")
	db.Exec("PRAGMA synchronous=NORMAL")
	db.Exec("PRAGMA cache_size=10000")
	db.Exec("PRAGMA temp_store=MEMORY")
	db.Exec("PRAGMA busy_timeout=5000")

	// Auto migrate models
	err = db.AutoMigrate(
		&model.User{},
		&model.Plan{},
		&model.Order{},
		&model.Node{},
		&model.TrafficLog{},
		&model.Inbound{},
		&model.SubscriptionPlan{},
		&model.Webhook{},
		&model.Admin{},
	)
	if err != nil {
		return nil, err
	}

	return db, nil
}
