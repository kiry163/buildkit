package service

import (
	"context"
	"errors"
	"testing"

	"demo/internal/model"
)

type fakeTodoRepository struct {
	todos  map[uint]model.Todo
	nextID uint
}

func newFakeTodoRepository() *fakeTodoRepository {
	return &fakeTodoRepository{
		todos:  make(map[uint]model.Todo),
		nextID: 1,
	}
}

func (r *fakeTodoRepository) Create(_ context.Context, todo *model.Todo) error {
	todo.ID = r.nextID
	r.nextID++
	r.todos[todo.ID] = *todo
	return nil
}

func (r *fakeTodoRepository) List(_ context.Context) ([]model.Todo, error) {
	todos := make([]model.Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		todos = append(todos, todo)
	}
	return todos, nil
}

func (r *fakeTodoRepository) FindByID(_ context.Context, id uint) (model.Todo, error) {
	todo, ok := r.todos[id]
	if !ok {
		return model.Todo{}, ErrTodoNotFound
	}
	return todo, nil
}

func (r *fakeTodoRepository) Update(_ context.Context, todo *model.Todo) error {
	if _, ok := r.todos[todo.ID]; !ok {
		return ErrTodoNotFound
	}
	r.todos[todo.ID] = *todo
	return nil
}

func (r *fakeTodoRepository) Delete(_ context.Context, id uint) error {
	if _, ok := r.todos[id]; !ok {
		return ErrTodoNotFound
	}
	delete(r.todos, id)
	return nil
}

func TestTodoServiceCreateTrimsTitle(t *testing.T) {
	svc := NewTodoService(newFakeTodoRepository())

	todo, err := svc.Create(context.Background(), "  buy milk  ")
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if todo.ID == 0 {
		t.Fatal("expected created todo to have id")
	}
	if todo.Title != "buy milk" {
		t.Fatalf("expected trimmed title, got %q", todo.Title)
	}
	if todo.Completed {
		t.Fatal("expected new todo to be incomplete")
	}
}

func TestTodoServiceRejectsEmptyTitle(t *testing.T) {
	svc := NewTodoService(newFakeTodoRepository())

	_, err := svc.Create(context.Background(), "  ")
	if !errors.Is(err, ErrInvalidTodoTitle) {
		t.Fatalf("expected ErrInvalidTodoTitle, got %v", err)
	}
}

func TestTodoServiceUpdatesTodo(t *testing.T) {
	svc := NewTodoService(newFakeTodoRepository())
	todo, err := svc.Create(context.Background(), "buy milk")
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	updated, err := svc.Update(context.Background(), todo.ID, " write tests ", true)
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}

	if updated.Title != "write tests" {
		t.Fatalf("expected updated title, got %q", updated.Title)
	}
	if !updated.Completed {
		t.Fatal("expected todo to be completed")
	}
}
