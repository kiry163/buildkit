package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"demo/internal/model"
	"demo/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type fakeTodoService struct {
	todos []model.Todo
}

func (s *fakeTodoService) Create(_ context.Context, title string) (model.Todo, error) {
	if title == "" {
		return model.Todo{}, service.ErrInvalidTodoTitle
	}
	return model.Todo{ID: 1, Title: title}, nil
}

func (s *fakeTodoService) List(_ context.Context) ([]model.Todo, error) {
	return s.todos, nil
}

func (s *fakeTodoService) FindByID(_ context.Context, id uint) (model.Todo, error) {
	for _, todo := range s.todos {
		if todo.ID == id {
			return todo, nil
		}
	}
	return model.Todo{}, service.ErrTodoNotFound
}

func (s *fakeTodoService) Update(_ context.Context, id uint, title string, completed bool) (model.Todo, error) {
	for _, todo := range s.todos {
		if todo.ID == id {
			todo.Title = title
			todo.Completed = completed
			return todo, nil
		}
	}
	return model.Todo{}, service.ErrTodoNotFound
}

func (s *fakeTodoService) Delete(_ context.Context, id uint) error {
	for _, todo := range s.todos {
		if todo.ID == id {
			return nil
		}
	}
	return service.ErrTodoNotFound
}

func TestTodoHandlerCreate(t *testing.T) {
	h := NewTodoHandler(&fakeTodoService{}, zerolog.Nop())
	engine := gin.New()
	engine.POST("/todos", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(`{"title":"buy milk"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rec.Code)
	}

	var body model.Todo
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.ID != 1 || body.Title != "buy milk" || body.Completed {
		t.Fatalf("unexpected todo response: %#v", body)
	}
}

func TestTodoHandlerReturnsValidationError(t *testing.T) {
	h := NewTodoHandler(&fakeTodoService{}, zerolog.Nop())
	engine := gin.New()
	engine.POST("/todos", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(`{"title":""}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestTodoHandlerGetNotFound(t *testing.T) {
	h := NewTodoHandler(&fakeTodoService{}, zerolog.Nop())
	engine := gin.New()
	engine.GET("/todos/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/todos/404", nil)
	rec := httptest.NewRecorder()

	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestTodoHandlerRejectsInvalidID(t *testing.T) {
	h := NewTodoHandler(&fakeTodoService{}, zerolog.Nop())
	engine := gin.New()
	engine.GET("/todos/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/todos/not-a-number", nil)
	rec := httptest.NewRecorder()

	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestStatusForTodoError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "validation", err: service.ErrInvalidTodoTitle, want: http.StatusBadRequest},
		{name: "not found", err: service.ErrTodoNotFound, want: http.StatusNotFound},
		{name: "internal", err: errors.New("database failed"), want: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statusForTodoError(tt.err); got != tt.want {
				t.Fatalf("expected status %d, got %d", tt.want, got)
			}
		})
	}
}
