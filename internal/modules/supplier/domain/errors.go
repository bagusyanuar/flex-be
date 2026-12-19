package domain

import "errors"

var (
	ErrSupplierNotFound      = errors.New("supplier not found")
	ErrInvalidSupplierStatus = errors.New("invalid supplier status")
	ErrSupplierInUse         = errors.New("supplier is currently in use by purchase records")
)
