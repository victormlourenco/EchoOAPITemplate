package handlers

import (
	"net/http"
	"time"

	"github.com/victorlourenco/echo-oapi-template/api"
	"github.com/victorlourenco/echo-oapi-template/pkg/config"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	config *config.Config
	logger *zap.Logger
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(config *config.Config, logger *zap.Logger) *HealthHandler {
	return &HealthHandler{
		config: config,
		logger: logger,
	}
}

// GetHealth handles GET /health
func (h *HealthHandler) GetHealth(ctx echo.Context) error {
	now := time.Now()
	status := "ok"
	response := api.HealthResponse{
		Status:    &status,
		Timestamp: &now,
	}
	return ctx.JSON(http.StatusOK, response)
}

