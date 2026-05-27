package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"demo/internal/model"
	"demo/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type TodoService interface {
	Create(ctx context.Context, title string) (model.Todo, error)
	List(ctx context.Context) ([]model.Todo, error)
	FindByID(ctx context.Context, id uint) (model.Todo, error)
	Update(ctx context.Context, id uint, title string, completed bool) (model.Todo, error)
	Delete(ctx context.Context, id uint) error
}

type TodoHandler struct {
	service TodoService
	logger  zerolog.Logger
}

type createTodoRequest struct {
	Title string `json:"title" binding:"required"`
}

type updateTodoRequest struct {
	Title     string `json:"title" binding:"required"`
	Completed bool   `json:"completed"`
}

func NewTodoHandler(service TodoService, logger zerolog.Logger) *TodoHandler {
	return &TodoHandler{
		service: service,
		logger:  logger,
	}
}

func (h *TodoHandler) Create(c *gin.Context) {
	var req createTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	todo, err := h.service.Create(c.Request.Context(), req.Title)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, todo)
}

func (h *TodoHandler) List(c *gin.Context) {
	todos, err := h.service.List(c.Request.Context())
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, todos)
}

func (h *TodoHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	todo, err := h.service.FindByID(c.Request.Context(), id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, todo)
}

func (h *TodoHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req updateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	todo, err := h.service.Update(c.Request.Context(), id, req.Title, req.Completed)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, todo)
}

func (h *TodoHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		h.writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0, false
	}
	return uint(id), true
}

func (h *TodoHandler) writeError(c *gin.Context, err error) {
	status := statusForTodoError(err)
	if status == http.StatusInternalServerError {
		h.logger.Error().Err(err).Msg("todo request failed")
	}
	c.JSON(status, gin.H{"error": err.Error()})
}

func statusForTodoError(err error) int {
	switch {
	case errors.Is(err, service.ErrInvalidTodoTitle):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrTodoNotFound):
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}
