package domain

import "errors"

var (
	ErrCustomerNotFound      = errors.New("customer not found")
	ErrInvalidCustomerStatus = errors.New("invalid customer status")
	ErrCustomerInUse         = errors.New("customer is currently in use by sales records")
)
