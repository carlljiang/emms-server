package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"

	"github.com/emms-org/emms-server/internal/config"
)

var DB *gorm.DB

// InitDB initializes database based on driver type in config.
func InitDB(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	logLevel := logger.Info
	if cfg.MaxOpenConns > 100 {
		logLevel = logger.Warn
	}

	var dialector gorm.Dialector

	switch cfg.Driver {
	case "sqlite":
		dialector = sqlite.Open(cfg.DBFile)
		log.Printf("[DB] Using SQLite driver, file: %s", cfg.DBFile)
	default:
		dialector = mysql.New(mysql.Config{
			DSN:                       cfg.DSN(),
			DefaultStringSize:         255,
			SkipInitializeWithVersion: false,
		})
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	// Connection pool settings (MySQL only; harmless defaults for SQLite)
	if sqlDB, err := db.DB(); err == nil {
		if cfg.Driver != "sqlite" {
			sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
			sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
			sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
		}
	}

	DB = db
	log.Printf("[DB] Connected successfully (driver: %s)", cfg.Driver)
	return db, nil
}

// InitMySQL is a convenience alias for backward compatibility.
func InitMySQL(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	return InitDB(cfg)
}

func AutoMigrate(db *gorm.DB, models ...interface{}) error {
	for _, m := range models {
		mgr := db
		// InnoDB only for MySQL
		if db.Dialector.Name() != "sqlite" {
			mgr = db.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci")
		}
		if err := mgr.AutoMigrate(m); err != nil {
			return fmt.Errorf("auto migrate failed: %w", err)
		}
	}
	log.Println("[DB] Auto migration completed")
	return nil
}

func Close() {
	if DB != nil {
		sqlDB, _ := DB.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	}
}

func WithTimeout(timeout time.Duration) *gorm.DB {
	return DB.Session(&gorm.Session{})
}
