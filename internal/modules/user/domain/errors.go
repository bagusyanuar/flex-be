package domain

import "errors"

var (
	ErrUserNotFound           = errors.New("user not found")
	ErrUsernameAlreadyExists  = errors.New("username already in use")
	ErrInvalidUserStatus      = errors.New("invalid user status")
	ErrCannotDeactivateSelf   = errors.New("cannot deactivate your own account")
	ErrCannotDeleteSelf       = errors.New("cannot delete your own account")
)
