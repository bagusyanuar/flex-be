package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/flex-be/pkg/contextutil"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// Auth guards route groups requiring a valid RS256 Bearer token.
func Auth(manager *jwt.Manager) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get(fiber.HeaderAuthorization)
		if header == "" {
			return response.Fail(c, fiber.StatusUnauthorized, "AUTH_UNAUTHORIZED", "authorization header is required")
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return response.Fail(c, fiber.StatusUnauthorized, "AUTH_UNAUTHORIZED", "authorization header must use Bearer <token> format")
		}

		claims, err := manager.ParseToken(parts[1])
		if err != nil {
			return response.Fail(c, fiber.StatusUnauthorized, "AUTH_TOKEN_EXPIRED", "invalid or expired token")
		}

		contextutil.SetUserID(c, claims.UserID)
		contextutil.SetUserRole(c, claims.Role)
		if claims.RoleID != "" {
			contextutil.SetUserRoleID(c, claims.RoleID)
		}
		if claims.Email != "" {
			contextutil.SetUserEmail(c, claims.Email)
		}
		if claims.OrganizationID != "" {
			contextutil.SetOrganizationID(c, claims.OrganizationID)
		}
		if claims.BrandID != "" {
			contextutil.SetBrandID(c, claims.BrandID)
		}
		if claims.OutletID != "" {
			contextutil.SetOutletID(c, claims.OutletID)
		}
		c.Locals("claims", claims)

		return c.Next()
	}
}

// RequireRoles restricts endpoint access to users possessing one of the allowed roles.
// The DEVELOPER role bypasses role restrictions.
func RequireRoles(allowedRoles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		userRole := contextutil.GetUserRole(c)
		if userRole == "" {
			return response.Fail(c, fiber.StatusForbidden, "AUTH_FORBIDDEN", "access denied: user role not found")
		}

		if strings.EqualFold(userRole, "DEVELOPER") {
			return c.Next()
		}

		for _, role := range allowedRoles {
			if strings.EqualFold(role, userRole) {
				return c.Next()
			}
		}

		return response.Fail(c, fiber.StatusForbidden, "AUTH_FORBIDDEN_ROLE", "access denied: insufficient role permissions")
	}
}
