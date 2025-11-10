package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/victorlourenco/echo-oapi-template/api"
	"github.com/victorlourenco/echo-oapi-template/internal/models"

	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockService is a mock implementation of Service for testing
type mockService struct {
	users  map[int64]*models.User
	nextID int64
}

func newMockService() *mockService {
	return &mockService{
		users:  make(map[int64]*models.User),
		nextID: 1,
	}
}

func (m *mockService) GetAll() ([]*models.User, error) {
	users := make([]*models.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func (m *mockService) GetByID(id int64) (*models.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, models.ErrUserNotFound
	}
	return user, nil
}

func (m *mockService) Create(name, email string) (*models.User, error) {
	if name == "" {
		return nil, models.ErrNameRequired
	}
	if email == "" {
		return nil, models.ErrEmailRequired
	}

	user := &models.User{
		ID:    m.nextID,
		Name:  name,
		Email: email,
	}
	m.users[m.nextID] = user
	m.nextID++
	return user, nil
}

func (m *mockService) Update(id int64, name, email *string) (*models.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, models.ErrUserNotFound
	}

	if name != nil {
		user.Name = *name
	}
	if email != nil {
		user.Email = *email
	}

	return user, nil
}

func (m *mockService) Delete(id int64) error {
	if _, exists := m.users[id]; !exists {
		return models.ErrUserNotFound
	}
	delete(m.users, id)
	return nil
}

func setupEcho() *echo.Echo {
	e := echo.New()
	return e
}

func TestUserHandler_GetUsers(t *testing.T) {
	mockSvc := newMockService()
	mockSvc.Create("John Doe", "john@example.com")
	mockSvc.Create("Jane Doe", "jane@example.com")

	handler := NewUserHandler(getTestConfig(), getTestLogger(), mockSvc)
	e := setupEcho()

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handler.GetUsers(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var users []api.User
	err = json.Unmarshal(rec.Body.Bytes(), &users)
	require.NoError(t, err)
	assert.Len(t, users, 2)
}

func TestUserHandler_CreateUser(t *testing.T) {
	mockSvc := newMockService()
	handler := NewUserHandler(getTestConfig(), getTestLogger(), mockSvc)
	e := setupEcho()

	tests := []struct {
		name           string
		body           api.CreateUserRequest
		expectedStatus int
		validateFunc   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful creation",
			body: api.CreateUserRequest{
				Name:  "John Doe",
				Email: openapi_types.Email("john@example.com"),
			},
			expectedStatus: http.StatusCreated,
			validateFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var user api.User
				err := json.Unmarshal(rec.Body.Bytes(), &user)
				require.NoError(t, err)
				assert.NotNil(t, user.Id)
				assert.Equal(t, "John Doe", *user.Name)
			},
		},
		{
			name: "missing name",
			body: api.CreateUserRequest{
				Name:  "",
				Email: openapi_types.Email("john@example.com"),
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "missing email",
			body: api.CreateUserRequest{
				Name:  "John Doe",
				Email: openapi_types.Email(""),
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid JSON",
			body:           api.CreateUserRequest{},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			err := handler.CreateUser(c)
			if tt.name == "invalid JSON" {
				// For invalid JSON, we need to send malformed JSON
				req = httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString("{invalid}"))
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				rec = httptest.NewRecorder()
				c = e.NewContext(req, rec)
				err = handler.CreateUser(c)
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, rec.Code)

			if tt.validateFunc != nil {
				tt.validateFunc(t, rec)
			}
		})
	}
}

func TestUserHandler_GetUser(t *testing.T) {
	mockSvc := newMockService()
	created, _ := mockSvc.Create("John Doe", "john@example.com")

	handler := NewUserHandler(getTestConfig(), getTestLogger(), mockSvc)
	e := setupEcho()

	// Test successful get
	req := httptest.NewRequest(http.MethodGet, "/users/:id", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("1")

	err := handler.GetUser(c, created.ID)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var user api.User
	err = json.Unmarshal(rec.Body.Bytes(), &user)
	require.NoError(t, err)
	assert.Equal(t, created.ID, *user.Id)

	// Test not found
	req = httptest.NewRequest(http.MethodGet, "/users/:id", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("999")

	err = handler.GetUser(c, 999)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestUserHandler_UpdateUser(t *testing.T) {
	mockSvc := newMockService()
	created, _ := mockSvc.Create("John Doe", "john@example.com")

	handler := NewUserHandler(getTestConfig(), getTestLogger(), mockSvc)
	e := setupEcho()

	// Test successful update
	newName := "John Updated"
	updateReq := api.UpdateUserRequest{
		Name: &newName,
	}

	body, _ := json.Marshal(updateReq)
	req := httptest.NewRequest(http.MethodPut, "/users/:id", bytes.NewBuffer(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("1")

	err := handler.UpdateUser(c, created.ID)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var user api.User
	err = json.Unmarshal(rec.Body.Bytes(), &user)
	require.NoError(t, err)
	assert.Equal(t, "John Updated", *user.Name)

	// Test not found
	req = httptest.NewRequest(http.MethodPut, "/users/:id", bytes.NewBuffer(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("999")

	err = handler.UpdateUser(c, 999)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestUserHandler_DeleteUser(t *testing.T) {
	mockSvc := newMockService()
	created, _ := mockSvc.Create("John Doe", "john@example.com")

	handler := NewUserHandler(getTestConfig(), getTestLogger(), mockSvc)
	e := setupEcho()

	// Test successful delete
	req := httptest.NewRequest(http.MethodDelete, "/users/:id", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("1")

	err := handler.DeleteUser(c, created.ID)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, rec.Code)

	// Test not found
	req = httptest.NewRequest(http.MethodDelete, "/users/:id", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("999")

	err = handler.DeleteUser(c, 999)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}
