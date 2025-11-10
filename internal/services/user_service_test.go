package services

import (
	"testing"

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

// mockRepository is a mock implementation of Repository for testing
type mockRepository struct {
	users map[int64]*models.User
	nextID int64
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		users:  make(map[int64]*models.User),
		nextID: 1,
	}
}

func (m *mockRepository) GetAll() ([]*models.User, error) {
	users := make([]*models.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func (m *mockRepository) GetByID(id int64) (*models.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, models.ErrUserNotFound
	}
	return user, nil
}

func (m *mockRepository) Create(user *models.User) error {
	user.ID = m.nextID
	m.users[m.nextID] = user
	m.nextID++
	return nil
}

func (m *mockRepository) Update(user *models.User) error {
	if _, exists := m.users[user.ID]; !exists {
		return models.ErrUserNotFound
	}
	m.users[user.ID] = user
	return nil
}

func (m *mockRepository) Delete(id int64) error {
	if _, exists := m.users[id]; !exists {
		return models.ErrUserNotFound
	}
	delete(m.users, id)
	return nil
}

func TestService_Create(t *testing.T) {
	repo := newMockRepository()
	service := NewService(getTestConfig(), getTestLogger(), repo)

	// Test successful creation
	user, err := service.Create("John Doe", "john@example.com")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if user.ID == 0 {
		t.Error("Expected user ID to be set")
	}

	if user.Name != "John Doe" {
		t.Errorf("Expected name 'John Doe', got %s", user.Name)
	}

	if user.Email != "john@example.com" {
		t.Errorf("Expected email 'john@example.com', got %s", user.Email)
	}

	if user.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	// Test validation - empty name
	_, err = service.Create("", "email@example.com")
	if err != models.ErrNameRequired {
		t.Errorf("Expected ErrNameRequired, got %v", err)
	}

	// Test validation - empty email
	_, err = service.Create("Name", "")
	if err != models.ErrEmailRequired {
		t.Errorf("Expected ErrEmailRequired, got %v", err)
	}
}

func TestService_GetByID(t *testing.T) {
	repo := newMockRepository()
	service := NewService(getTestConfig(), getTestLogger(), repo)

	// Create a user first
	created, _ := service.Create("John Doe", "john@example.com")

	// Test getting existing user
	user, err := service.GetByID(created.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if user.ID != created.ID {
		t.Errorf("Expected user ID %d, got %d", created.ID, user.ID)
	}

	// Test getting non-existent user
	_, err = service.GetByID(999)
	if err != models.ErrUserNotFound {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

func TestService_GetAll(t *testing.T) {
	repo := newMockRepository()
	service := NewService(getTestConfig(), getTestLogger(), repo)

	// Initially should be empty
	users, err := service.GetAll()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(users) != 0 {
		t.Errorf("Expected 0 users, got %d", len(users))
	}

	// Create some users
	service.Create("John Doe", "john@example.com")
	service.Create("Jane Doe", "jane@example.com")

	users, err = service.GetAll()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(users) != 2 {
		t.Errorf("Expected 2 users, got %d", len(users))
	}
}

func TestService_Update(t *testing.T) {
	repo := newMockRepository()
	service := NewService(getTestConfig(), getTestLogger(), repo)

	// Create a user first
	created, _ := service.Create("John Doe", "john@example.com")

	// Test updating name only
	newName := "John Updated"
	updated, err := service.Update(created.ID, &newName, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if updated.Name != "John Updated" {
		t.Errorf("Expected name 'John Updated', got %s", updated.Name)
	}

	if updated.Email != created.Email {
		t.Errorf("Expected email to remain '%s', got %s", created.Email, updated.Email)
	}

	// Test updating email only
	newEmail := "john.updated@example.com"
	updated, err = service.Update(created.ID, nil, &newEmail)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if updated.Email != "john.updated@example.com" {
		t.Errorf("Expected email 'john.updated@example.com', got %s", updated.Email)
	}

	// Test updating both
	newName2 := "John Final"
	newEmail2 := "john.final@example.com"
	updated, err = service.Update(created.ID, &newName2, &newEmail2)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if updated.Name != "John Final" {
		t.Errorf("Expected name 'John Final', got %s", updated.Name)
	}

	if updated.Email != "john.final@example.com" {
		t.Errorf("Expected email 'john.final@example.com', got %s", updated.Email)
	}

	// Test updating non-existent user
	_, err = service.Update(999, &newName, nil)
	if err != models.ErrUserNotFound {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

func TestService_Delete(t *testing.T) {
	repo := newMockRepository()
	service := NewService(getTestConfig(), getTestLogger(), repo)

	// Create a user first
	created, _ := service.Create("John Doe", "john@example.com")

	// Delete the user
	err := service.Delete(created.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify deletion
	_, err = service.GetByID(created.ID)
	if err != models.ErrUserNotFound {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}

	// Test deleting non-existent user
	err = service.Delete(999)
	if err != models.ErrUserNotFound {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

