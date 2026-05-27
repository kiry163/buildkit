package bootstrap

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"demo/internal/config"
	"demo/internal/handler"
	"demo/internal/model"
	"demo/internal/repository"
	"demo/internal/router"
	"demo/internal/service"
	"demo/pkg/cache"
	"demo/pkg/database"
	"demo/pkg/logger"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type App struct {
	cfg    config.Config
	logger zerolog.Logger
	db     *gorm.DB
	cache  *redis.Client
	router *router.Router
}

func New() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.Log, os.Stdout)
	db, err := database.Open(cfg)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.AutoMigrate(&model.Todo{}); err != nil {
		return nil, fmt.Errorf("auto migrate database: %w", err)
	}

	redisClient := cache.New(cfg)
	repo := repository.New(db)
	todoService := service.NewTodoService(repo)
	todoHandler := handler.NewTodoHandler(todoService, log)
	r := router.New(cfg, log, todoHandler)
	return &App{
		cfg:    cfg,
		logger: log,
		db:     db,
		cache:  redisClient,
		router: r,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	addr := fmt.Sprintf(":%d", a.cfg.Server.Port)
	a.logger.Info().Str("addr", addr).Msg("server starting")
	server := &http.Server{
		Addr:    addr,
		Handler: a.router.Engine(),
	}
	return runServer(ctx, server, 10*time.Second, a.logger)
}
