package domain

import "errors"

var (
	ErrRoleNotFound               = errors.New("role not found")
	ErrRoleCodeAlreadyExists      = errors.New("role code already in use")
	ErrCannotDeleteSystemRole     = errors.New("cannot delete built-in system role")
	ErrCannotModifySystemRoleCode = errors.New("cannot change built-in system role code")
	ErrInvalidRoleStatus          = errors.New("invalid role status")
	ErrPermissionNotFound         = errors.New("one or more permissions not found")
)
