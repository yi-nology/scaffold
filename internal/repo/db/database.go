package db

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/oekit/gormx"
	"github.com/oekit/gormx/sqlitedrv"
	"github.com/oekit/logx"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"scaffold/internal/conf"
)

var DB *gorm.DB

// Init 打开数据库：mysql/postgres 走 gormx，sqlite 走 sqlitedrv（纯 Go 免 CGO）。
func Init(cfg *conf.DatabaseConfig) error {
	var (
		db  *gorm.DB
		err error
	)

	switch cfg.Driver {
	case "mysql":
		db, err = gormx.OpenMySQL(gormx.MySQLConfig{
			Host:           cfg.Host,
			Port:           cfg.Port,
			User:           cfg.User,
			Password:       cfg.Password,
			DBName:         cfg.DBName,
			MaxIdleConns:   cfg.MaxIdleConns,
			MaxOpenConns:   cfg.MaxOpenConns,
			ConnMaxLifeMin: cfg.ConnMaxLifetime / 60,
		}, gormx.WithConnectionPool(cfg.MaxOpenConns, cfg.MaxIdleConns,
			time.Duration(cfg.ConnMaxLifetime)*time.Second))
	case "postgres":
		db, err = gormx.Open(postgres.Open(cfg.DSN()),
			gormx.WithConnectionPool(cfg.MaxOpenConns, cfg.MaxIdleConns,
				time.Duration(cfg.ConnMaxLifetime)*time.Second))
	case "sqlite":
		if dir := filepath.Dir(cfg.DBName); dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return fmt.Errorf("failed to create sqlite directory: %w", err)
			}
		}
		db, err = sqlitedrv.Open(cfg.DBName,
			gormx.WithConnectionPool(1, 1, time.Hour))
	default:
		return fmt.Errorf("unsupported database driver: %s (supported: mysql, postgres, sqlite)", cfg.Driver)
	}
	if err != nil {
		DB = nil
		return fmt.Errorf("failed to connect database: %w", err)
	}

	DB = db
	logx.Info("database connected", "driver", cfg.Driver)
	return nil
}

func GetDB() *gorm.DB { return DB }

func Close() error {
	if DB == nil {
		return nil
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func AutoMigrate(models ...interface{}) error {
	if DB == nil {
		return nil
	}
	return DB.AutoMigrate(models...)
}
