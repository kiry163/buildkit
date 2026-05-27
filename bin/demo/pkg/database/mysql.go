package database

import (
	"fmt"
	"time"

	"demo/internal/config"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type poolSettings struct {
	maxIdleConns    int
	maxOpenConns    int
	connMaxLifetime time.Duration
}

func Open(cfg config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(gormmysql.Open(buildDSN(cfg.MySQL)), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	applyPool(sqlDB, poolConfig(cfg.MySQL))
	return db, nil
}

func buildDSN(cfg config.MySQLConfig) string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?parseTime=true&loc=Local",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
	)
}

func poolConfig(cfg config.MySQLConfig) poolSettings {
	return poolSettings{
		maxIdleConns:    cfg.MaxIdleConns,
		maxOpenConns:    cfg.MaxOpenConns,
		connMaxLifetime: cfg.ConnMaxLifetime,
	}
}

type sqlPool interface {
	SetMaxIdleConns(n int)
	SetMaxOpenConns(n int)
	SetConnMaxLifetime(d time.Duration)
}

func applyPool(db sqlPool, settings poolSettings) {
	if settings.maxIdleConns > 0 {
		db.SetMaxIdleConns(settings.maxIdleConns)
	}
	if settings.maxOpenConns > 0 {
		db.SetMaxOpenConns(settings.maxOpenConns)
	}
	if settings.connMaxLifetime > 0 {
		db.SetConnMaxLifetime(settings.connMaxLifetime)
	}
}
