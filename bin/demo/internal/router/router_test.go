package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"demo/internal/config"
	"demo/internal/handler"
	"github.com/rs/zerolog"
)

func TestRouterRegistersHealthRoute(t *testing.T) {
	r := New(config.Config{
		App: config.AppConfig{Name: "demo-api"},
	}, zerolog.Nop(), nil)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	r.Engine().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["name"] != "demo-api" {
		t.Fatalf("expected name demo-api, got %q", body["name"])
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status ok, got %q", body["status"])
	}
}

func TestRouterRegistersTodoRoutes(t *testing.T) {
	todoHandler := &handler.TodoHandler{}
	r := New(config.Config{}, zerolog.Nop(), todoHandler)

	routes := r.Engine().Routes()
	want := map[string]bool{
		http.MethodPost + " /todos":       false,
		http.MethodGet + " /todos":        false,
		http.MethodGet + " /todos/:id":    false,
		http.MethodPut + " /todos/:id":    false,
		http.MethodDelete + " /todos/:id": false,
	}

	for _, route := range routes {
		key := route.Method + " " + route.Path
		if _, ok := want[key]; ok {
			want[key] = true
		}
	}

	for route, found := range want {
		if !found {
			t.Fatalf("expected route %s to be registered", route)
		}
	}
}
