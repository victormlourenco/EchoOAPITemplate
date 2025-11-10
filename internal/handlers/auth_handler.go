package handlers

import (
	"net/http"

	"github.com/victorlourenco/echo-oapi-template/api"
	"github.com/victorlourenco/echo-oapi-template/pkg/auth"
	"github.com/victorlourenco/echo-oapi-template/pkg/config"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// AuthHandler handles authentication requests
type AuthHandler struct {
	config     *config.Config
	logger     *zap.Logger
	jwtManager *auth.JWTManager
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(config *config.Config, logger *zap.Logger, jwtManager *auth.JWTManager) *AuthHandler {
	return &AuthHandler{
		config:     config,
		logger:     logger,
		jwtManager: jwtManager,
	}
}

// Login handles POST /auth/login
func (h *AuthHandler) Login(ctx echo.Context) error {
	var req api.LoginRequest
	if err := ctx.Bind(&req); err != nil {
		h.logger.Warn("Invalid login request", zap.Error(err))
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}

	// Simple authentication (in production, verify against database)
	// For demo purposes, accept any email/password combination
	// In a real app, you would:
	// 1. Look up user by email
	// 2. Verify password hash
	// 3. Generate token with actual user ID

	email := string(req.Email)
	if email == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Email is required")
	}
	if req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Password is required")
	}

	// For demo: use a mock user ID (in production, get from database)
	userID := int64(1)

	// Generate JWT token
	token, err := h.jwtManager.GenerateToken(userID, email)
	if err != nil {
		h.logger.Error("Failed to generate token", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to generate token")
	}

	h.logger.Info("User logged in",
		zap.String("email", email),
		zap.Int64("user_id", userID),
	)

	response := api.LoginResponse{
		Token: &token,
		Type:  stringPtr("Bearer"),
	}

	return ctx.JSON(http.StatusOK, response)
}

