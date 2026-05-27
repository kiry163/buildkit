package bootstrap

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

type fakeServer struct {
	listenStarted  chan struct{}
	shutdownCalled chan struct{}
	listenDone     chan error
	stopOnShutdown bool
}

func newFakeServer() *fakeServer {
	return &fakeServer{
		listenStarted:  make(chan struct{}),
		shutdownCalled: make(chan struct{}),
		listenDone:     make(chan error, 1),
		stopOnShutdown: true,
	}
}

func (s *fakeServer) ListenAndServe() error {
	close(s.listenStarted)
	return <-s.listenDone
}

func (s *fakeServer) Shutdown(context.Context) error {
	close(s.shutdownCalled)
	if s.stopOnShutdown {
		s.listenDone <- http.ErrServerClosed
	}
	return nil
}

func TestRunServerShutsDownWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := newFakeServer()
	done := make(chan error, 1)

	go func() {
		done <- runServer(ctx, server, 100*time.Millisecond, zerolog.Nop())
	}()

	<-server.listenStarted
	cancel()

	select {
	case <-server.shutdownCalled:
	case <-time.After(time.Second):
		t.Fatal("expected server shutdown to be called")
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("expected runServer to return")
	}
}

func TestRunServerReturnsListenError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := newFakeServer()
	want := http.ErrAbortHandler

	done := make(chan error, 1)
	go func() {
		done <- runServer(ctx, server, 100*time.Millisecond, zerolog.Nop())
	}()

	<-server.listenStarted
	server.listenDone <- want

	select {
	case err := <-done:
		if err != want {
			t.Fatalf("expected listen error %v, got %v", want, err)
		}
	case <-time.After(time.Second):
		t.Fatal("expected runServer to return")
	}
}

func TestRunServerReturnsTimeoutWhenServerDoesNotStopAfterShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := newFakeServer()
	server.stopOnShutdown = false
	done := make(chan error, 1)

	go func() {
		done <- runServer(ctx, server, time.Millisecond, zerolog.Nop())
	}()

	<-server.listenStarted
	cancel()
	<-server.shutdownCalled

	select {
	case err := <-done:
		if err != context.DeadlineExceeded {
			t.Fatalf("expected context deadline exceeded, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("expected runServer to return after shutdown timeout")
	}
}
