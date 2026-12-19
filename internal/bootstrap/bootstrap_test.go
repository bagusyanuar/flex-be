package bootstrap_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/bootstrap"
	"github.com/bagusyanuar/flex-be/internal/config"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
)

func TestSetupApp_HealthAndJWKS(t *testing.T) {
	cfg := config.Load()
	app := bootstrap.SetupApp(cfg, nil, zap.NewNop())

	resp, err := app.Test(httptest.NewRequest("GET", "/health", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	resp, err = app.Test(httptest.NewRequest("GET", "/health/live", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	resp, err = app.Test(httptest.NewRequest("GET", "/health/ready", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusServiceUnavailable, resp.StatusCode)

	resp, err = app.Test(httptest.NewRequest("GET", "/.well-known/jwks.json", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var jwks jwt.JWKS
	assert.NoError(t, json.NewDecoder(resp.Body).Decode(&jwks))
	assert.Len(t, jwks.Keys, 1)
	assert.Equal(t, "RS256", jwks.Keys[0].Alg)
}
