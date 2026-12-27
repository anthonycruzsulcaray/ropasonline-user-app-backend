package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/config"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/postgres"
	httptransport "github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("la API se detuvo", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) (runErr error) {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	connectCtx, cancelConnect := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := postgres.Open(connectCtx, cfg)
	cancelConnect()
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			runErr = errors.Join(runErr, errors.New("no se pudo cerrar el pool PostgreSQL"))
		}
	}()
	userRepository := postgres.NewUserRepository(db)
	userService := application.NewUserService(userRepository)
	purchaseService := application.NewPurchaseService(postgres.NewPurchaseRepository(db))
	handler := httptransport.NewHandler(userService, purchaseService)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("iniciando servidor HTTP", "address", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
	}
	return nil
}
