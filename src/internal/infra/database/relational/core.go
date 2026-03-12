package relational

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlog "gorm.io/gorm/logger"
)

func NewConnect(dbURL, log_level string) (*gorm.DB, error) {
	var logger gormlog.Interface

	switch log_level {
	case "info":
		logger = gormlog.Default.LogMode(gormlog.Info)
	case "warn":
		logger = gormlog.Default.LogMode(gormlog.Warn)
	case "error":
		logger = gormlog.Default.LogMode(gormlog.Error)
	default:
		logger = gormlog.Default.LogMode(gormlog.Silent)
	}

	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{
		Logger:         logger,
		TranslateError: true,
	})
	if err != nil {
		return nil, err
	}

	return db, nil
}
