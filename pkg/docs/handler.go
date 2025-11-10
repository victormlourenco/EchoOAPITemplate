package docs

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/MarceloPetrucio/go-scalar-api-reference"
	"github.com/labstack/echo/v4"
)

// Handler handles documentation requests
type Handler struct{}

// NewHandler creates a new docs handler
func NewHandler() *Handler {
	return &Handler{}
}

// GetOpenAPISpec serves the OpenAPI specification file
func (h *Handler) GetOpenAPISpec(ctx echo.Context) error {
	// Try to read from project root (when running from project directory)
	// or from parent directory (when running from cmd/)
	var data []byte
	var err error

	// Try project root first
	data, err = os.ReadFile("openapi.yaml")
	if err != nil {
		// Try from parent directory (if running from cmd/)
		data, err = os.ReadFile(filepath.Join("..", "openapi.yaml"))
		if err != nil {
			// Try absolute path from current working directory
			wd, _ := os.Getwd()
			data, err = os.ReadFile(filepath.Join(wd, "openapi.yaml"))
			if err != nil {
				return ctx.JSON(http.StatusInternalServerError, map[string]string{
					"error": "Failed to read OpenAPI specification: " + err.Error(),
				})
			}
		}
	}

	// Set content type to YAML
	ctx.Response().Header().Set("Content-Type", "application/yaml")

	return ctx.String(http.StatusOK, string(data))
}

// GetScalarAPIReference serves the Scalar API reference documentation
func (h *Handler) GetScalarAPIReference(ctx echo.Context) error {
	// Get the base URL for the OpenAPI spec
	specURL := "/openapi.yaml"

	// Try to get the request scheme and host
	if ctx.Request().TLS != nil {
		specURL = "https://" + ctx.Request().Host + specURL
	} else {
		specURL = "http://" + ctx.Request().Host + specURL
	}

	htmlContent, err := scalar.ApiReferenceHTML(&scalar.Options{
		SpecURL: specURL,
		CustomOptions: scalar.CustomOptions{
			PageTitle: "API Reference",
		},
		DarkMode: true,
	})
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to generate API reference",
		})
	}

	return ctx.HTML(http.StatusOK, htmlContent)
}

