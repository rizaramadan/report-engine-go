package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	otelecho "go.opentelemetry.io/contrib/instrumentation/github.com/labstack/echo/otelecho"
	"go.opentelemetry.io/otel"

	"report-engine-go/src/config"
	"report-engine-go/src/handler"
	customMiddleware "report-engine-go/src/middleware"
	"report-engine-go/src/service"
)

func main() {
	// Initialize logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		slog.Error("Failed to load config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	slog.Info("Configuration loaded", slog.String("port", cfg.Port), slog.String("chrome_url", cfg.ChromeURL))

	// Initialize OpenTelemetry tracer
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tp, err := customMiddleware.InitTracer(ctx, "report-engine", cfg.JaegerEndpoint)
	if err != nil {
		slog.Error("Failed to initialize tracer", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			slog.Error("Failed to shutdown tracer", slog.String("error", err.Error()))
		}
	}()

	// Get tracer
	tracer := otel.Tracer("report-engine")

	// Initialize services
	pdfService := service.NewPDFService(cfg.ChromeURL, tracer)

	s3Service, err := service.NewS3Service(cfg.AWSRegion, cfg.S3Bucket, cfg.S3AccessKey, cfg.S3SecretKey, cfg.S3Endpoint, tracer)
	if err != nil {
		slog.Error("Failed to initialize S3 service", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Initialize handler
	pdfHandler := handler.NewPDFHandler(pdfService, s3Service, tracer)

	// Setup Echo server
	e := echo.New()

	// Add middlewares
	e.Use(otelecho.Middleware("report-engine"))
	e.Use(customMiddleware.LoggerMiddleware())
	e.Use(middleware.Recover())

	// Register routes
	e.POST("/generatePDFFromURLV4", pdfHandler.GeneratePDFFromURLV4)
	e.GET("/health", pdfHandler.Health)

	// Start server in a goroutine
	go func() {
		slog.Info("Starting server", slog.String("port", cfg.Port))
		if err := e.Start(":" + cfg.Port); err != nil && err != http.ErrServerClosed {
			slog.Error("Server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server...")

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := e.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server shutdown error", slog.String("error", err.Error()))
		os.Exit(1)
	}

	slog.Info("Server stopped")
}
