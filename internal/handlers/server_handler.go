package handlers

import (
	"github.com/victorlourenco/echo-oapi-template/internal/services"
	"github.com/victorlourenco/echo-oapi-template/pkg/config"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// ServerHandler implements the api.ServerInterface
type ServerHandler struct {
	userHandler   *UserHandler
	healthHandler *HealthHandler
	authHandler   *AuthHandler
}

// NewServerHandler creates a new server handler that implements api.ServerInterface
func NewServerHandler(config *config.Config, logger *zap.Logger, userService services.Service, authHandler *AuthHandler) *ServerHandler {
	return &ServerHandler{
		userHandler:   NewUserHandler(config, logger, userService),
		healthHandler: NewHealthHandler(config, logger),
		authHandler:   authHandler,
	}
}

// Login handles POST /auth/login
func (h *ServerHandler) Login(ctx echo.Context) error {
	return h.authHandler.Login(ctx)
}

// GetHealth handles GET /health
func (h *ServerHandler) GetHealth(ctx echo.Context) error {
	return h.healthHandler.GetHealth(ctx)
}

// GetUsers handles GET /users
func (h *ServerHandler) GetUsers(ctx echo.Context) error {
	return h.userHandler.GetUsers(ctx)
}

// CreateUser handles POST /users
func (h *ServerHandler) CreateUser(ctx echo.Context) error {
	return h.userHandler.CreateUser(ctx)
}

// GetUser handles GET /users/{id}
func (h *ServerHandler) GetUser(ctx echo.Context, id int64) error {
	return h.userHandler.GetUser(ctx, id)
}

// UpdateUser handles PUT /users/{id}
func (h *ServerHandler) UpdateUser(ctx echo.Context, id int64) error {
	return h.userHandler.UpdateUser(ctx, id)
}

// DeleteUser handles DELETE /users/{id}
func (h *ServerHandler) DeleteUser(ctx echo.Context, id int64) error {
	return h.userHandler.DeleteUser(ctx, id)
}
