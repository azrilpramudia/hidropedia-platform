package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/config"
	"github.com/azrilpramudia/hidropedia-platform/internal/handler/health"
	"github.com/azrilpramudia/hidropedia-platform/internal/modules/auth"
	"github.com/azrilpramudia/hidropedia-platform/internal/modules/contacts"
	"github.com/azrilpramudia/hidropedia-platform/internal/modules/content"
	"github.com/azrilpramudia/hidropedia-platform/internal/modules/media"
	"github.com/azrilpramudia/hidropedia-platform/internal/platform/database"
	"github.com/azrilpramudia/hidropedia-platform/internal/platform/logger"
	"github.com/azrilpramudia/hidropedia-platform/internal/platform/storage"
	"github.com/azrilpramudia/hidropedia-platform/internal/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(); err != nil {
		slog.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	appLogger := logger.New()
	slog.SetDefault(appLogger)
	appConfig, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	gin.SetMode(gin.ReleaseMode)

	pool, err := database.NewPool(appConfig)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	authService := auth.NewService(auth.NewPostgresRepository(pool), appConfig.SessionTTL)
	authHandler := auth.NewHTTPHandler(authService, appLogger, appConfig.AppEnv == "production")
	storageCtx, cancelStorage := context.WithTimeout(context.Background(), 10*time.Second)
	objectStore, err := storage.NewS3(storageCtx, appConfig.StorageEndpoint, appConfig.StorageRegion, appConfig.StorageBucket, appConfig.StorageAccessKey, appConfig.StorageSecretKey)
	cancelStorage()
	if err != nil {
		return fmt.Errorf("connect to object storage: %w", err)
	}
	contentService := content.NewService(content.NewPostgresRepository(pool, appConfig.MediaPublicBaseURL))
	contentHandler := content.NewHTTPHandler(contentService, appLogger)
	mediaService := media.NewService(media.NewPostgresRepository(pool, appConfig.MediaPublicBaseURL), objectStore, appConfig.MaxUploadSize, appLogger)
	mediaHandler := media.NewHTTPHandler(mediaService, appLogger, appConfig.MaxUploadSize)
	contactHandler := contacts.NewHTTPHandler(contacts.NewService(contacts.NewPostgresRepository(pool)), appLogger)
	api, err := routes.New(appLogger, appConfig.CORSAllowedOrigins, health.NewHandler(pool, appConfig.DBHealthTimeout, appLogger, objectStore), authHandler, contentHandler, mediaHandler, contactHandler, authService, appConfig.AppEnv == "production")
	if err != nil {
		return fmt.Errorf("configure routes: %w", err)
	}
	server := &http.Server{
		Addr:              ":" + appConfig.APIPort,
		Handler:           api,
		ReadHeaderTimeout: 5 * time.Second,
	}
	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrors := make(chan error, 1)
	go func() {
		appLogger.Info("API listening", "address", server.Addr, "environment", appConfig.AppEnv)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve API: %w", err)
	case <-shutdownCtx.Done():
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			return fmt.Errorf("shutdown API: %w", err)
		}
		appLogger.Info("API shutdown completed")
		return nil
	}
}
