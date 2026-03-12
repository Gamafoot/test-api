package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"suscord/internal/config"
	"suscord/internal/infra/database/relational"
	implStorage "suscord/internal/infra/database/relational/storage"
	"suscord/internal/service"
	"suscord/pkg/logger"

	"github.com/pkg/errors"
)

type App struct {
	httpServer *httpServer
	shutdown   func()
}

func NewApp() (*App, error) {
	cfg := config.GetConfig()

	db, err := relational.NewConnect(cfg.Database.DSN, cfg.Database.LogLevel)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	storage := implStorage.NewGormStorage(db)

	logFilePath := fmt.Sprintf("%s/app.log", cfg.Logger.Folder)
	if err = os.MkdirAll(cfg.Logger.Folder, 0o755); err != nil {
		return nil, errors.WithStack(err)
	}

	logger, cleanup, err := logger.NewSugaredLogger(logger.Config{
		FilePath:   logFilePath,
		MaxSizeMB:  100,
		MaxBackups: 5,
		MaxAgeDays: 30,
		Compress:   true,
		Level:      cfg.Logger.Level,
	})
	if err != nil {
		return nil, errors.WithStack(err)
	}

	service := service.NewService(storage, logger)

	app := new(App)
	app.httpServer = NewHttpServer(fmt.Sprintf("%s:%s", cfg.Api.Host, cfg.Api.Port), service, logger)
	app.shutdown = func() {
		cleanup()

		sqlDB, err := db.DB()
		if err != nil {
			log.Printf("fail get sql.DB: %v", err)
		}

		if err = sqlDB.Close(); err != nil {
			log.Printf("fail close database connection: %v", err)
		}
	}

	return app, nil
}

func (a *App) RunApi() error {
	log.Printf("server started: http://%s", a.httpServer.server.Addr)
	return a.httpServer.Run()
}

func (a *App) Shutdown(ctx context.Context) {
	if err := a.httpServer.Shutdown(ctx); err != nil {
		log.Printf("fail server shutdown: %v", err)
	}
	a.shutdown()
}
