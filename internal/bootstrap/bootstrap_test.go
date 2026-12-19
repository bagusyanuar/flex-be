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

func TestSetupApp_OpenAPIDocs(t *testing.T) {
	cfg := config.Load()
	app := bootstrap.SetupApp(cfg, nil, zap.NewNop())

	endpoints := []string{
		"/docs",
		"/docs/common.yaml",
		"/docs/versions.json",
		"/docs/modules/auth.yaml",
		"/docs/modules/user.yaml",
		"/docs/modules/rbac.yaml",
		"/docs/modules/uom.yaml",
		"/docs/modules/material.yaml",
		"/docs/modules/supplier.yaml",
		"/docs/modules/customer.yaml",
	}

	for _, ep := range endpoints {
		resp, err := app.Test(httptest.NewRequest("GET", ep, nil))
		assert.NoError(t, err, ep)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode, ep)
	}

	resp, err := app.Test(httptest.NewRequest("GET", "/swagger", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusFound, resp.StatusCode)
}
