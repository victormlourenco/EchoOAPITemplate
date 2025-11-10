package repositories

import (
	"testing"
	"time"

	"github.com/victorlourenco/echo-oapi-template/pkg/config"
	"github.com/victorlourenco/echo-oapi-template/internal/models"

	"go.uber.org/zap"
)

func getTestConfig() *config.Config {
	return &config.Config{
		App: config.AppConfig{
			Env:      "test",
			LogLevel: "debug",
		},
		Server: config.ServerConfig{
			Port: "8080",
		},
	}
}

func getTestLogger() *zap.Logger {
	logger, _ := zap.NewDevelopment()
	return logger
}

func TestInMemoryRepository_Create(t *testing.T) {
	repo := NewInMemoryRepository(getTestConfig(), getTestLogger())

	user := &models.User{
		Name:      "John Doe",
		Email:     "john@example.com",
		CreatedAt: time.Now(),
	}

	err := repo.Create(user)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if user.ID != 1 {
		t.Errorf("Expected user ID to be 1, got %d", user.ID)
	}

	// Create another user
	user2 := &models.User{
		Name:      "Jane Doe",
		Email:     "jane@example.com",
		CreatedAt: time.Now(),
	}

	err = repo.Create(user2)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if user2.ID != 2 {
		t.Errorf("Expected user ID to be 2, got %d", user2.ID)
	}
}

func TestInMemoryRepository_GetByID(t *testing.T) {
	repo := NewInMemoryRepository(getTestConfig(), getTestLogger())

	user := &models.User{
		Name:      "John Doe",
		Email:     "john@example.com",
		CreatedAt: time.Now(),
	}

	repo.Create(user)

	// Test getting existing user
	found, err := repo.GetByID(1)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if found.ID != user.ID {
		t.Errorf("Expected user ID %d, got %d", user.ID, found.ID)
	}

	if found.Name != user.Name {
		t.Errorf("Expected user name %s, got %s", user.Name, found.Name)
	}

	// Test getting non-existent user
	_, err = repo.GetByID(999)
	if err != ErrUserNotFound {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

func TestInMemoryRepository_GetAll(t *testing.T) {
	repo := NewInMemoryRepository(getTestConfig(), getTestLogger())

	// Initially should be empty
	users, err := repo.GetAll()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(users) != 0 {
		t.Errorf("Expected 0 users, got %d", len(users))
	}

	// Create some users
	user1 := &models.User{
		Name:      "John Doe",
		Email:     "john@example.com",
		CreatedAt: time.Now(),
	}
	user2 := &models.User{
		Name:      "Jane Doe",
		Email:     "jane@example.com",
		CreatedAt: time.Now(),
	}

	repo.Create(user1)
	repo.Create(user2)

	users, err = repo.GetAll()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(users) != 2 {
		t.Errorf("Expected 2 users, got %d", len(users))
	}
}

func TestInMemoryRepository_Update(t *testing.T) {
	repo := NewInMemoryRepository(getTestConfig(), getTestLogger())

	user := &models.User{
		Name:      "John Doe",
		Email:     "john@example.com",
		CreatedAt: time.Now(),
	}

	repo.Create(user)

	// Update the user
	user.Name = "John Updated"
	user.Email = "john.updated@example.com"

	err := repo.Update(user)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify the update
	updated, err := repo.GetByID(user.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if updated.Name != "John Updated" {
		t.Errorf("Expected name 'John Updated', got %s", updated.Name)
	}

	if updated.Email != "john.updated@example.com" {
		t.Errorf("Expected email 'john.updated@example.com', got %s", updated.Email)
	}

	// Test updating non-existent user
	nonExistent := &models.User{
		ID:    999,
		Name:  "Non Existent",
		Email: "nonexistent@example.com",
	}

	err = repo.Update(nonExistent)
	if err != ErrUserNotFound {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

func TestInMemoryRepository_Delete(t *testing.T) {
	repo := NewInMemoryRepository(getTestConfig(), getTestLogger())

	user := &models.User{
		Name:      "John Doe",
		Email:     "john@example.com",
		CreatedAt: time.Now(),
	}

	repo.Create(user)

	// Delete the user
	err := repo.Delete(1)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify deletion
	_, err = repo.GetByID(1)
	if err != ErrUserNotFound {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}

	// Test deleting non-existent user
	err = repo.Delete(999)
	if err != ErrUserNotFound {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

