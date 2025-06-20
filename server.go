package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/monilas/hello/postgres"
	"golang.org/x/sync/errgroup"
)

type Server struct {
	http.Server

	store postgres.Storage

	shutdownTimeout time.Duration

	lastHello string
}

func NewServer(store postgres.Storage, addr string) *Server {
	s := &Server{
		Server: http.Server{
			Addr:         addr,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
		},
		store:           store,
		shutdownTimeout: 15 * time.Second,
	}

	s.configureRoutes()

	return s
}

// configureRoutes sets up the routes and sets the handler for the server.
func (s *Server) configureRoutes() {
	mux := http.NewServeMux()

	mux.HandleFunc("/hello/{hello}", s.helloHandler)
	mux.HandleFunc("/many-hello/{count}", s.manyHelloHandler)
	mux.HandleFunc("/background-hello/{hello}", s.background_hello_handler)
	mux.HandleFunc("/channel-hello/{hello}", s.channelHelloHandler)

	s.Handler = mux
}

// Server starts the HTTP server and runs until the context is done. It will gracefully shut down the server when the
// context is canceled.
func (s *Server) Serve(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		<-ctx.Done()
		ctx, cancel := context.WithTimeout(ctx, s.shutdownTimeout)
		defer cancel()

		slog.Info("shutting down server", "timeout", s.shutdownTimeout)
		if err := s.Shutdown(ctx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}

		return nil
	})

	g.Go(func() error {
		slog.Info("starting server", "address", s.Addr)
		if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("listen and serve: %w", err)
		}
		return nil
	})

	return g.Wait()
}
