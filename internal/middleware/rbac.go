package middleware

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/flex-be/pkg/contextutil"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// PermissionChecker verifies whether a user holds a specific permission code.
type PermissionChecker interface {
	HasPermission(ctx context.Context, userID, permissionCode string) (bool, error)
}

// RequirePermission guards an endpoint by verifying that the authenticated user
// possesses the required permission (or holds the ADMINISTRATOR role).
func RequirePermission(checker PermissionChecker, permissionCode string) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, err := contextutil.GetUserID(c)
		if err != nil || userID == "" {
			return response.Fail(c, fiber.StatusUnauthorized, "AUTH_UNAUTHORIZED", "unauthorized")
		}

		allowed, err := checker.HasPermission(c.Context(), userID, permissionCode)
		if err != nil {
			return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to verify permissions")
		}
		if !allowed {
			return response.Fail(c, fiber.StatusForbidden, "AUTH_FORBIDDEN_PERMISSION", "access denied: insufficient permissions")
		}

		return c.Next()
	}
}
