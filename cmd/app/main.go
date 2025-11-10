package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/victorlourenco/echo-oapi-template/pkg/auth"
	"github.com/victorlourenco/echo-oapi-template/pkg/config"
	"github.com/victorlourenco/echo-oapi-template/internal/handlers"
	"github.com/victorlourenco/echo-oapi-template/internal/repositories"
	"github.com/victorlourenco/echo-oapi-template/internal/services"
	"github.com/victorlourenco/echo-oapi-template/pkg/docs"
	"github.com/victorlourenco/echo-oapi-template/pkg/logger"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		panic("Failed to load configuration: " + err.Error())
	}

	// Initialize logger
	if err := logger.Init(cfg.App.Env); err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	defer logger.Sync()

	log := logger.GetLogger()
	log.Info("Starting application",
		zap.String("env", cfg.App.Env),
		zap.String("port", cfg.Server.Port),
		zap.String("log_level", cfg.GetLogLevel()),
	)

	// Create Echo instance
	e := echo.New()

	// Middleware
	e.Use(logger.ZapLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Initialize repositories
	userRepo := repositories.NewInMemoryRepository(cfg, log)

	// Initialize services
	userService := services.NewService(cfg, log, userRepo)

	// Initialize JWT manager
	jwtManager := auth.NewJWTManager(cfg.Auth.JWTSecret, cfg.Auth.JWTExpiration, log)

	// Initialize auth handler
	authHandler := handlers.NewAuthHandler(cfg, log, jwtManager)

	// Initialize server handler (implements api.ServerInterface)
	serverHandler := handlers.NewServerHandler(cfg, log, userService, authHandler)

	// Create protected route group with JWT middleware
	protected := e.Group("")
	protected.Use(jwtManager.Middleware())

	// Register public routes (health, login, docs)
	e.GET("/health", serverHandler.GetHealth)
	e.POST("/auth/login", serverHandler.Login)

	// Register protected routes with JWT middleware
	protected.GET("/users", serverHandler.GetUsers)
	protected.POST("/users", serverHandler.CreateUser)
	protected.GET("/users/:id", func(c echo.Context) error {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Invalid user ID")
		}
		return serverHandler.GetUser(c, id)
	})
	protected.PUT("/users/:id", func(c echo.Context) error {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Invalid user ID")
		}
		return serverHandler.UpdateUser(c, id)
	})
	protected.DELETE("/users/:id", func(c echo.Context) error {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Invalid user ID")
		}
		return serverHandler.DeleteUser(c, id)
	})

	// Register documentation routes
	docsHandler := docs.NewHandler()
	e.GET("/docs", docsHandler.GetScalarAPIReference)
	e.GET("/openapi.yaml", docsHandler.GetOpenAPISpec)

	// Configure server timeouts
	e.Server.ReadTimeout = cfg.Server.ReadTimeout
	e.Server.WriteTimeout = cfg.Server.WriteTimeout
	e.Server.IdleTimeout = cfg.Server.IdleTimeout

	// Start server in a goroutine
	go func() {
		log.Info("Server starting",
			zap.String("port", cfg.Server.Port),
			zap.Duration("read_timeout", cfg.Server.ReadTimeout),
			zap.Duration("write_timeout", cfg.Server.WriteTimeout),
			zap.Duration("idle_timeout", cfg.Server.IdleTimeout),
		)
		if err := e.Start(":" + cfg.Server.Port); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	log.Info("Server exited")
}
