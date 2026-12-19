package domain

import "errors"

var (
	ErrInvalidCredentials     = errors.New("invalid username or password")
	ErrUserInactive           = errors.New("user account is inactive")
	ErrTooManyAttempts        = errors.New("too many failed login attempts, please try again later")
	ErrInvalidRefreshToken    = errors.New("invalid refresh token")
	ErrRefreshTokenExpired    = errors.New("refresh token expired")
	ErrRefreshTokenRevoked    = errors.New("refresh token has been revoked")
	ErrInvalidCurrentPassword = errors.New("current password is incorrect")
)
