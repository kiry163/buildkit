package service

import (
	"context"
	"errors"
	"strings"

	"demo/internal/model"
	"demo/internal/repository"
)

var (
	ErrInvalidTodoTitle = errors.New("todo title is required")
	ErrTodoNotFound     = errors.New("todo not found")
)

type TodoRepository interface {
	Create(ctx context.Context, todo *model.Todo) error
	List(ctx context.Context) ([]model.Todo, error)
	FindByID(ctx context.Context, id uint) (model.Todo, error)
	Update(ctx context.Context, todo *model.Todo) error
	Delete(ctx context.Context, id uint) error
}

type TodoService struct {
	repo TodoRepository
}

func NewTodoService(repo TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) Create(ctx context.Context, title string) (model.Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return model.Todo{}, ErrInvalidTodoTitle
	}

	todo := model.Todo{Title: title}
	if err := s.repo.Create(ctx, &todo); err != nil {
		return model.Todo{}, err
	}
	return todo, nil
}

func (s *TodoService) List(ctx context.Context) ([]model.Todo, error) {
	return s.repo.List(ctx)
}

func (s *TodoService) FindByID(ctx context.Context, id uint) (model.Todo, error) {
	todo, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return model.Todo{}, normalizeTodoError(err)
	}
	return todo, nil
}

func (s *TodoService) Update(ctx context.Context, id uint, title string, completed bool) (model.Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return model.Todo{}, ErrInvalidTodoTitle
	}

	todo, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return model.Todo{}, normalizeTodoError(err)
	}

	todo.Title = title
	todo.Completed = completed
	if err := s.repo.Update(ctx, &todo); err != nil {
		return model.Todo{}, normalizeTodoError(err)
	}
	return todo, nil
}

func (s *TodoService) Delete(ctx context.Context, id uint) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return normalizeTodoError(err)
	}
	return nil
}

func normalizeTodoError(err error) error {
	if errors.Is(err, repository.ErrNotFound) || errors.Is(err, ErrTodoNotFound) {
		return ErrTodoNotFound
	}
	return err
}
