package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/internal/config"
)

func TestLoad_DefaultsAndEnvOverride(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_PORT", "9090")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000, http://localhost:5173")

	cfg := config.Load()
	assert.Equal(t, "flex-be", cfg.AppName)
	assert.Equal(t, "9090", cfg.AppPort)
	assert.Equal(t, "flex_db", cfg.DBName)
	assert.Equal(t, []string{"http://localhost:3000", "http://localhost:5173"}, cfg.CORSAllowedOrigins)
}
