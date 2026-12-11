package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"

	"hr-backend/internal/adapter"
	"hr-backend/internal/auth"
	"hr-backend/internal/config"
	"hr-backend/internal/handlers"
	"hr-backend/internal/usecase"
	"hr-backend/migrations"
)

func main() {
	cfg := config.Load()

	db, err := sqlx.Connect("postgres", cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer db.Close()

	if err := runMigrations(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	userRepo := adapter.NewUserRepo(db)
	articleRepo := adapter.NewArticleRepo(db)
	uc := usecase.New(userRepo, articleRepo)

	authn := auth.NewAuthenticator(buildValidator(cfg), cfg.KeycloakClientID)
	h := handlers.New(uc, authn)

	srv := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: h.Router(),
	}

	go func() {
		log.Printf("http server listening on :%s (auth mode: %s)", cfg.HTTPPort, cfg.AuthMode)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Println("server stopped")
}

func buildValidator(cfg config.Config) auth.Validator {
	if cfg.AuthMode == "production" {
		return auth.NewProductionValidator(cfg.KeycloakJWKSURL)
	}
	return auth.DemoValidator{}
}

func runMigrations(db *sqlx.DB) error {
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(db.DB, ".")
}
