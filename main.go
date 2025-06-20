package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/monilas/hello/postgres"
)

var (
	dbURL      string
	listenAddr string
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := run(ctx); err != nil {
		slog.Error("run exited with error", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	flag.StringVar(&dbURL, "dburl", "postgres://postgres:postgres@localhost:5432/postgres", "Database connection URL")
	flag.StringVar(&listenAddr, "listen", ":8080", "HTTP server listen address")
	flag.Parse()

	db, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return err
	}

	server := NewServer(postgres.New(db), listenAddr)

	return server.Serve(ctx)
}
