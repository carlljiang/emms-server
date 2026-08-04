package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"

	"github.com/emms-org/emms-server/internal/config"
)

var DB *gorm.DB

func InitMySQL(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	logLevel := logger.Info
	if cfg.MaxOpenConns > 100 {
		logLevel = logger.Warn
	}

	dialector := mysql.New(mysql.Config{
		DSN:                       cfg.DSN(),
		DefaultStringSize:         255,
		SkipInitializeWithVersion: false,
	})

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	DB = db
	log.Println("[DB] MySQL connected successfully")
	return db, nil
}

func AutoMigrate(db *gorm.DB, models ...interface{}) error {
	for _, m := range models {
		if err := db.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci").
			AutoMigrate(m); err != nil {
			return fmt.Errorf("auto migrate failed: %w", err)
		}
		tableName := db.NamingStrategy.TableName("")
		_ = tableName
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
