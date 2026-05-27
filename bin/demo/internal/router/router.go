package router

import (
	"net/http"

	"demo/internal/handler"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"demo/internal/config"
)

type Router struct {
	engine *gin.Engine
}

func New(cfg config.Config, log zerolog.Logger, todoHandler *handler.TodoHandler) *Router {
	_ = log
	engine := gin.New()
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"name":   cfg.App.Name,
			"status": "ok",
		})
	})
	if todoHandler != nil {
		engine.POST("/todos", todoHandler.Create)
		engine.GET("/todos", todoHandler.List)
		engine.GET("/todos/:id", todoHandler.Get)
		engine.PUT("/todos/:id", todoHandler.Update)
		engine.DELETE("/todos/:id", todoHandler.Delete)
	}
	return &Router{engine: engine}
}

func (r *Router) Engine() *gin.Engine {
	return r.engine
}
