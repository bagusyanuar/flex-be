package delivery

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	"github.com/bagusyanuar/flex-be/internal/modules/auth/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/auth/usecase"
	userdomain "github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/pkg/contextutil"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// AuthHandler handles HTTP requests for authentication and session management.
type AuthHandler struct {
	uc         *usecase.AuthUsecase
	cookieName string
	isProd     bool
}

// NewAuthHandler registers auth routes on the provided API router group.
func NewAuthHandler(
	api fiber.Router,
	uc *usecase.AuthUsecase,
	jwtManager *jwt.Manager,
	cookieName string,
	isProd bool,
) *AuthHandler {
	if cookieName == "" {
		cookieName = "flex_refresh_token"
	}

	h := &AuthHandler{
		uc:         uc,
		cookieName: cookieName,
		isProd:     isProd,
	}

	group := api.Group("/auth")
	group.Post("/login", h.Login)
	group.Post("/refresh", h.Refresh)
	group.Post("/logout", h.Logout)
	group.Get("/me", middleware.Auth(jwtManager), h.Me)
	group.Patch("/change-password", middleware.Auth(jwtManager), h.ChangePassword)

	return h
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	tokens, err := h.uc.Login(c.Context(), usecase.LoginInput{
		Username:  req.Username,
		Password:  req.Password,
		UserAgent: c.Get(fiber.HeaderUserAgent),
		IPAddress: c.IP(),
	})
	if err != nil {
		return mapAuthError(c, err)
	}

	h.setRefreshCookie(c, tokens.RefreshToken, tokens.RefreshExpiresAt)

	return response.Success(c, fiber.StatusOK, "login successful", LoginResponse{
		AccessToken: tokens.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   tokens.ExpiresIn,
		User:        toAuthUserResponse(tokens.User, tokens.AuthContext),
	})
}

func (h *AuthHandler) Refresh(c fiber.Ctx) error {
	rawToken := c.Cookies(h.cookieName)
	if rawToken == "" {
		return response.Fail(c, fiber.StatusUnauthorized, "INVALID_REFRESH_TOKEN", "refresh token cookie is missing")
	}

	tokens, err := h.uc.Refresh(c.Context(), usecase.RefreshInput{
		RawRefreshToken: rawToken,
		UserAgent:       c.Get(fiber.HeaderUserAgent),
		IPAddress:       c.IP(),
	})
	if err != nil {
		h.clearRefreshCookie(c)
		return mapAuthError(c, err)
	}

	h.setRefreshCookie(c, tokens.RefreshToken, tokens.RefreshExpiresAt)

	return response.Success(c, fiber.StatusOK, "token refreshed", LoginResponse{
		AccessToken: tokens.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   tokens.ExpiresIn,
		User:        toAuthUserResponse(tokens.User, tokens.AuthContext),
	})
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	rawToken := c.Cookies(h.cookieName)
	if err := h.uc.Logout(c.Context(), rawToken); err != nil {
		return mapAuthError(c, err)
	}

	h.clearRefreshCookie(c)
	return response.Success(c, fiber.StatusOK, "logout successful", nil)
}

func (h *AuthHandler) Me(c fiber.Ctx) error {
	userID, err := contextutil.GetUserID(c)
	if err != nil || userID == "" {
		return response.Fail(c, fiber.StatusUnauthorized, "AUTH_UNAUTHORIZED", "unauthorized")
	}

	me, err := h.uc.Me(c.Context(), userID)
	if err != nil {
		return mapAuthError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "", toAuthUserResponse(me.User, me.AuthContext))
}

func (h *AuthHandler) ChangePassword(c fiber.Ctx) error {
	userID, err := contextutil.GetUserID(c)
	if err != nil || userID == "" {
		return response.Fail(c, fiber.StatusUnauthorized, "AUTH_UNAUTHORIZED", "unauthorized")
	}

	var req ChangePasswordRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	if err := h.uc.ChangePassword(c.Context(), userID, req.CurrentPassword, req.NewPassword); err != nil {
		return mapAuthError(c, err)
	}

	h.clearRefreshCookie(c)
	return response.Success(c, fiber.StatusOK, "password changed successfully", nil)
}

func (h *AuthHandler) setRefreshCookie(c fiber.Ctx, token string, expiresAt time.Time) {
	c.Cookie(&fiber.Cookie{
		Name:     h.cookieName,
		Value:    token,
		Path:     "/api/v1/auth",
		Expires:  expiresAt,
		HTTPOnly: true,
		Secure:   h.isProd,
		SameSite: "Lax",
	})
}

func (h *AuthHandler) clearRefreshCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     h.cookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HTTPOnly: true,
		Secure:   h.isProd,
		SameSite: "Lax",
	})
}

func mapAuthError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		return response.Fail(c, fiber.StatusUnauthorized, "INVALID_CREDENTIALS", err.Error())
	case errors.Is(err, domain.ErrUserInactive):
		return response.Fail(c, fiber.StatusForbidden, "USER_INACTIVE", err.Error())
	case errors.Is(err, domain.ErrTooManyAttempts):
		return response.Fail(c, fiber.StatusTooManyRequests, "TOO_MANY_ATTEMPTS", err.Error())
	case errors.Is(err, domain.ErrInvalidRefreshToken):
		return response.Fail(c, fiber.StatusUnauthorized, "INVALID_REFRESH_TOKEN", err.Error())
	case errors.Is(err, domain.ErrRefreshTokenExpired):
		return response.Fail(c, fiber.StatusUnauthorized, "REFRESH_TOKEN_EXPIRED", err.Error())
	case errors.Is(err, domain.ErrRefreshTokenRevoked):
		return response.Fail(c, fiber.StatusUnauthorized, "REFRESH_TOKEN_REVOKED", err.Error())
	case errors.Is(err, domain.ErrInvalidCurrentPassword):
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_CURRENT_PASSWORD", err.Error())
	case errors.Is(err, userdomain.ErrUserNotFound):
		return response.Fail(c, fiber.StatusNotFound, "USER_NOT_FOUND", err.Error())
	default:
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
	}
}
