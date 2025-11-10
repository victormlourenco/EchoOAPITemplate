package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/victorlourenco/echo-oapi-template/api"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)


func TestHealthHandler_GetHealth(t *testing.T) {
	handler := NewHealthHandler(getTestConfig(), getTestLogger())
	e := echo.New()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handler.GetHealth(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var response api.HealthResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.NotNil(t, response.Status)
	assert.Equal(t, "ok", *response.Status)
	assert.NotNil(t, response.Timestamp)
	
	// Verify timestamp is recent (within last minute)
	now := time.Now()
	diff := now.Sub(*response.Timestamp)
	if diff < 0 {
		diff = -diff
	}
	assert.True(t, diff < time.Minute, "Timestamp should be recent")
}

