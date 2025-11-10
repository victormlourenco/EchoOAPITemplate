package services

import (
	"time"

	"github.com/victorlourenco/echo-oapi-template/internal/models"
	"github.com/victorlourenco/echo-oapi-template/internal/repositories"
	"github.com/victorlourenco/echo-oapi-template/pkg/config"

	"go.uber.org/zap"
)

// Service defines the business logic interface for users
type Service interface {
	GetAll() ([]*models.User, error)
	GetByID(id int64) (*models.User, error)
	Create(name, email string) (*models.User, error)
	Update(id int64, name, email *string) (*models.User, error)
	Delete(id int64) error
}

// service implements the Service interface
type service struct {
	config *config.Config
	logger *zap.Logger
	repo   repositories.Repository
}

// NewService creates a new user service
func NewService(config *config.Config, logger *zap.Logger, repo repositories.Repository) Service {
	return &service{
		config: config,
		logger: logger,
		repo:   repo,
	}
}

// GetAll returns all users
func (s *service) GetAll() ([]*models.User, error) {
	return s.repo.GetAll()
}

// GetByID returns a user by ID
func (s *service) GetByID(id int64) (*models.User, error) {
	return s.repo.GetByID(id)
}

// Create creates a new user
func (s *service) Create(name, email string) (*models.User, error) {
	if name == "" {
		s.logger.Warn("Validation failed: name required")
		return nil, models.ErrNameRequired
	}
	if email == "" {
		s.logger.Warn("Validation failed: email required")
		return nil, models.ErrEmailRequired
	}

	user := &models.User{
		Name:      name,
		Email:     email,
		CreatedAt: time.Now(),
	}

	if err := s.repo.Create(user); err != nil {
		s.logger.Error("Failed to create user in repository", zap.Error(err))
		return nil, err
	}

	s.logger.Info("User created in service", zap.Int64("user_id", user.ID), zap.String("email", user.Email))
	return user, nil
}

// Update updates an existing user
func (s *service) Update(id int64, name, email *string) (*models.User, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		s.logger.Warn("User not found for update", zap.Int64("user_id", id), zap.Error(err))
		return nil, err
	}

	if name != nil {
		user.Name = *name
	}
	if email != nil {
		user.Email = *email
	}

	if err := s.repo.Update(user); err != nil {
		s.logger.Error("Failed to update user in repository", zap.Int64("user_id", id), zap.Error(err))
		return nil, err
	}

	s.logger.Info("User updated in service", zap.Int64("user_id", id))
	return user, nil
}

// Delete deletes a user by ID
func (s *service) Delete(id int64) error {
	if err := s.repo.Delete(id); err != nil {
		s.logger.Warn("Failed to delete user", zap.Int64("user_id", id), zap.Error(err))
		return err
	}
	s.logger.Info("User deleted in service", zap.Int64("user_id", id))
	return nil
}
