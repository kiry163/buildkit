package cache

import (
	"fmt"

	"demo/internal/config"
	"github.com/redis/go-redis/v9"
)

func New(cfg config.Config) *redis.Client {
	return redis.NewClient(options(cfg.Redis))
}

func options(cfg config.RedisConfig) *redis.Options {
	return &redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	}
}
