package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"go-rest-service/internal/config"
	"go-rest-service/internal/db"
	"go-rest-service/internal/handler"
	"go-rest-service/internal/logging"
	"go-rest-service/internal/store"
	"go-rest-service/internal/swagger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	logging.Setup(cfg.Logging.Level, cfg.Logging.Format)

	slog.Info("startup", "phase", "migrations_begin")
	if err := db.MigrateUp(cfg.Database.URL); err != nil {
		slog.Error("startup", "phase", "migrations", "err", err)
		os.Exit(1)
	}
	ctx := context.Background()
	pg, err := store.NewPostgres(ctx, cfg.Database.URL)
	if err != nil {
		slog.Error("startup", "phase", "postgres_pool", "err", err)
		os.Exit(1)
	}
	defer pg.Close()

	api := &handler.SubscriptionsAPI{Store: pg}

	mux := http.NewServeMux()
	swagger.Register(mux)
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("POST /api/v1/subscriptions", api.Create)
	mux.HandleFunc("GET /api/v1/subscriptions", api.List)
	mux.HandleFunc("GET /api/v1/subscriptions/total-cost", api.PeriodTotalCost)
	mux.HandleFunc("PATCH /api/v1/subscriptions/{id}", api.Patch)
	mux.HandleFunc("GET /api/v1/subscriptions/{id}", api.Read)
	mux.HandleFunc("PUT /api/v1/subscriptions/{id}", api.Update)
	mux.HandleFunc("DELETE /api/v1/subscriptions/{id}", api.Delete)

	addr := cfg.HTTPAddr()
	slog.Info("http_listen", "addr", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("http_server", "err", err)
		os.Exit(1)
	}
}
