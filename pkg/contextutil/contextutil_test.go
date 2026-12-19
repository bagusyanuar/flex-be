package contextutil_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/pkg/contextutil"
)

func TestContextUtil_ContextValues(t *testing.T) {
	ctx := contextutil.WithUserID(context.Background(), "usr-123")
	userID, ok := contextutil.FromContextUserID(ctx)
	assert.True(t, ok)
	assert.Equal(t, "usr-123", userID)

	ctx = contextutil.WithValue(ctx, "custom_key", 42)
	val, ok := contextutil.FromContext[int](ctx, "custom_key")
	assert.True(t, ok)
	assert.Equal(t, 42, val)
}

func TestContextUtil_FiberLocals(t *testing.T) {
	app := fiber.New()
	app.Get("/me", func(c fiber.Ctx) error {
		_, err := contextutil.GetUserID(c)
		assert.ErrorIs(t, err, contextutil.ErrUserUnauthenticated)

		contextutil.SetUserID(c, "usr-1")
		contextutil.SetUserEmail(c, "kasir@flex-inventory.com")
		contextutil.SetUserRole(c, "CASHIER")

		id, err := contextutil.GetUserID(c)
		assert.NoError(t, err)
		assert.Equal(t, "usr-1", id)
		assert.Equal(t, "kasir@flex-inventory.com", contextutil.GetUserEmail(c))
		assert.Equal(t, "CASHIER", contextutil.GetUserRole(c))
		return c.SendStatus(fiber.StatusOK)
	})

	resp, err := app.Test(httptest.NewRequest("GET", "/me", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}
