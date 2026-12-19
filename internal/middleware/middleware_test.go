package middleware_test

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	"github.com/bagusyanuar/flex-be/pkg/contextutil"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
)

func TestAuthAndRequireRolesMiddleware(t *testing.T) {
	privKey, pubKey, err := jwt.GenerateRSAKeyPair(2048)
	assert.NoError(t, err)

	mgr := jwt.NewRSAManager(privKey, pubKey, "iss", "aud")

	cashierToken, err := mgr.GenerateToken(jwt.TokenPayload{
		UserID:   "usr-cashier",
		Role:     "CASHIER",
		Duration: time.Hour,
	})
	assert.NoError(t, err)

	devToken, err := mgr.GenerateToken(jwt.TokenPayload{
		UserID:   "usr-dev",
		Role:     "DEVELOPER",
		Duration: time.Hour,
	})
	assert.NoError(t, err)

	app := fiber.New()
	app.Get("/protected", middleware.Auth(mgr), middleware.RequireRoles("OWNER", "MANAGER"), func(c fiber.Ctx) error {
		return c.SendString(contextutil.MustGetUserID(c))
	})

	// Missing Authorization header -> 401
	resp, err := app.Test(httptest.NewRequest("GET", "/protected", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)

	// Insufficient role -> 403
	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+cashierToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusForbidden, resp.StatusCode)

	// DEVELOPER bypass -> 200
	reqDev := httptest.NewRequest("GET", "/protected", nil)
	reqDev.Header.Set("Authorization", "Bearer "+devToken)
	resp, err = app.Test(reqDev)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}
