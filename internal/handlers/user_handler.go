package handlers

import (
	"net/http"

	"github.com/victorlourenco/echo-oapi-template/api"
	"github.com/victorlourenco/echo-oapi-template/pkg/config"
	"github.com/victorlourenco/echo-oapi-template/internal/models"
	"github.com/victorlourenco/echo-oapi-template/internal/services"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// UserHandler handles HTTP requests for users
type UserHandler struct {
	config  *config.Config
	logger  *zap.Logger
	service services.Service
}

// NewUserHandler creates a new user handler
func NewUserHandler(config *config.Config, logger *zap.Logger, service services.Service) *UserHandler {
	return &UserHandler{
		config:  config,
		logger:  logger,
		service: service,
	}
}

// GetUsers handles GET /users
func (h *UserHandler) GetUsers(ctx echo.Context) error {
	users, err := h.service.GetAll()
	if err != nil {
		h.logger.Error("Failed to get users", zap.Error(err))
		return ctx.JSON(http.StatusInternalServerError, api.Error{
			Message: stringPtr("Failed to get users"),
			Code:    intPtr(http.StatusInternalServerError),
		})
	}

	apiUsers := make([]api.User, 0, len(users))
	for _, user := range users {
		apiUsers = append(apiUsers, *user.ToAPI())
	}

	h.logger.Info("Retrieved users", zap.Int("count", len(apiUsers)))
	return ctx.JSON(http.StatusOK, apiUsers)
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(ctx echo.Context) error {
	var req api.CreateUserRequest
	if err := ctx.Bind(&req); err != nil {
		h.logger.Warn("Invalid request body", zap.Error(err))
		return ctx.JSON(http.StatusBadRequest, api.Error{
			Message: stringPtr("Invalid request body"),
			Code:    intPtr(http.StatusBadRequest),
		})
	}

	user, err := h.service.Create(req.Name, string(req.Email))
	if err != nil {
		if err == models.ErrNameRequired || err == models.ErrEmailRequired {
			h.logger.Warn("Validation error", zap.Error(err), zap.String("name", req.Name), zap.String("email", string(req.Email)))
			return ctx.JSON(http.StatusBadRequest, api.Error{
				Message: stringPtr(err.Error()),
				Code:    intPtr(http.StatusBadRequest),
			})
		}
		h.logger.Error("Failed to create user", zap.Error(err))
		return ctx.JSON(http.StatusInternalServerError, api.Error{
			Message: stringPtr("Failed to create user"),
			Code:    intPtr(http.StatusInternalServerError),
		})
	}

	h.logger.Info("User created", zap.Int64("user_id", user.ID), zap.String("email", user.Email))
	return ctx.JSON(http.StatusCreated, user.ToAPI())
}

// GetUser handles GET /users/{id}
func (h *UserHandler) GetUser(ctx echo.Context, id int64) error {
	user, err := h.service.GetByID(id)
	if err != nil {
		if err == models.ErrUserNotFound {
			h.logger.Warn("User not found", zap.Int64("user_id", id))
			return ctx.JSON(http.StatusNotFound, api.Error{
				Message: stringPtr("User not found"),
				Code:    intPtr(http.StatusNotFound),
			})
		}
		h.logger.Error("Failed to get user", zap.Int64("user_id", id), zap.Error(err))
		return ctx.JSON(http.StatusInternalServerError, api.Error{
			Message: stringPtr("Failed to get user"),
			Code:    intPtr(http.StatusInternalServerError),
		})
	}

	h.logger.Info("User retrieved", zap.Int64("user_id", id))
	return ctx.JSON(http.StatusOK, user.ToAPI())
}

// UpdateUser handles PUT /users/{id}
func (h *UserHandler) UpdateUser(ctx echo.Context, id int64) error {
	var req api.UpdateUserRequest
	if err := ctx.Bind(&req); err != nil {
		h.logger.Warn("Invalid request body", zap.Error(err), zap.Int64("user_id", id))
		return ctx.JSON(http.StatusBadRequest, api.Error{
			Message: stringPtr("Invalid request body"),
			Code:    intPtr(http.StatusBadRequest),
		})
	}

	var email *string
	if req.Email != nil {
		emailStr := string(*req.Email)
		email = &emailStr
	}

	user, err := h.service.Update(id, req.Name, email)
	if err != nil {
		if err == models.ErrUserNotFound {
			h.logger.Warn("User not found for update", zap.Int64("user_id", id))
			return ctx.JSON(http.StatusNotFound, api.Error{
				Message: stringPtr("User not found"),
				Code:    intPtr(http.StatusNotFound),
			})
		}
		h.logger.Error("Failed to update user", zap.Int64("user_id", id), zap.Error(err))
		return ctx.JSON(http.StatusInternalServerError, api.Error{
			Message: stringPtr("Failed to update user"),
			Code:    intPtr(http.StatusInternalServerError),
		})
	}

	h.logger.Info("User updated", zap.Int64("user_id", id))
	return ctx.JSON(http.StatusOK, user.ToAPI())
}

// DeleteUser handles DELETE /users/{id}
func (h *UserHandler) DeleteUser(ctx echo.Context, id int64) error {
	if err := h.service.Delete(id); err != nil {
		if err == models.ErrUserNotFound {
			h.logger.Warn("User not found for deletion", zap.Int64("user_id", id))
			return ctx.JSON(http.StatusNotFound, api.Error{
				Message: stringPtr("User not found"),
				Code:    intPtr(http.StatusNotFound),
			})
		}
		h.logger.Error("Failed to delete user", zap.Int64("user_id", id), zap.Error(err))
		return ctx.JSON(http.StatusInternalServerError, api.Error{
			Message: stringPtr("Failed to delete user"),
			Code:    intPtr(http.StatusInternalServerError),
		})
	}

	h.logger.Info("User deleted", zap.Int64("user_id", id))
	return ctx.NoContent(http.StatusNoContent)
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}

