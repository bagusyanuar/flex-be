package domain

import "errors"

var (
	ErrUoMNotFound          = errors.New("uom not found")
	ErrUoMCodeAlreadyExists = errors.New("uom code already in use")
	ErrInvalidUoMStatus     = errors.New("invalid uom status")
	ErrUoMInUse             = errors.New("uom is currently in use by active materials")
)
