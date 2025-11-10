package repositories

import (
	"github.com/victorlourenco/echo-oapi-template/pkg/config"
	"github.com/victorlourenco/echo-oapi-template/internal/models"

	"go.uber.org/zap"
)

var (
	ErrUserNotFound = models.ErrUserNotFound
)

// Repository defines the interface for user data access
type Repository interface {
	GetAll() ([]*models.User, error)
	GetByID(id int64) (*models.User, error)
	Create(user *models.User) error
	Update(user *models.User) error
	Delete(id int64) error
}

// InMemoryRepository is an in-memory implementation of Repository
type InMemoryRepository struct {
	config *config.Config
	logger *zap.Logger
	users  map[int64]*models.User
	nextID int64
}

// NewInMemoryRepository creates a new in-memory repository
func NewInMemoryRepository(config *config.Config, logger *zap.Logger) *InMemoryRepository {
	return &InMemoryRepository{
		config: config,
		logger: logger,
		users:  make(map[int64]*models.User),
		nextID: 1,
	}
}

// GetAll returns all users
func (r *InMemoryRepository) GetAll() ([]*models.User, error) {
	users := make([]*models.User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, user)
	}
	return users, nil
}

// GetByID returns a user by ID
func (r *InMemoryRepository) GetByID(id int64) (*models.User, error) {
	user, exists := r.users[id]
	if !exists {
		r.logger.Debug("User not found in repository", zap.Int64("user_id", id))
		return nil, ErrUserNotFound
	}
	return user, nil
}

// Create creates a new user
func (r *InMemoryRepository) Create(user *models.User) error {
	user.ID = r.nextID
	r.users[r.nextID] = user
	r.logger.Debug("User created in repository", zap.Int64("user_id", user.ID), zap.String("email", user.Email))
	r.nextID++
	return nil
}

// Update updates an existing user
func (r *InMemoryRepository) Update(user *models.User) error {
	if _, exists := r.users[user.ID]; !exists {
		r.logger.Debug("User not found for update in repository", zap.Int64("user_id", user.ID))
		return ErrUserNotFound
	}
	r.users[user.ID] = user
	r.logger.Debug("User updated in repository", zap.Int64("user_id", user.ID))
	return nil
}

// Delete deletes a user by ID
func (r *InMemoryRepository) Delete(id int64) error {
	if _, exists := r.users[id]; !exists {
		r.logger.Debug("User not found for deletion in repository", zap.Int64("user_id", id))
		return ErrUserNotFound
	}
	delete(r.users, id)
	r.logger.Debug("User deleted from repository", zap.Int64("user_id", id))
	return nil
}

