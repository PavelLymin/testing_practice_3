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

	"subscription-service/internal/config"
	"subscription-service/internal/httpapi"
	"subscription-service/internal/repository/sqlite"
	"subscription-service/internal/security"
	"subscription-service/internal/service"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading .env file")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 15*time.Second)
	store, err := sqlite.Open(startupCtx, cfg.DatabasePath)
	cancelStartup()
	if err != nil {
		log.Fatalf("initialize database: %v", err)
	}
	defer store.Close()

	usersRepo := sqlite.NewUsers(store)
	subscriptionsRepo := sqlite.NewSubscriptions(store)
	authService := service.NewAuthService(usersRepo)
	subscriptionsService := service.NewSubscriptionService(subscriptionsRepo)
	analyticsService := service.NewAnalyticsService(subscriptionsRepo, cfg.Currency)
	tokenManager := security.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.New(authService, subscriptionsService, analyticsService, tokenManager),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("subscription service listening on %s", cfg.HTTPAddr)
		serverErrors <- server.ListenAndServe()
	}()

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server: %v", err)
		}
	case <-stopCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
			_ = server.Close()
		}
	}
}
