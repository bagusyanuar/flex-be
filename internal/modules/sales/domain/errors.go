package domain

import "errors"

var (
	ErrSalesNotFound         = errors.New("sale not found")
	ErrCustomerRequired      = errors.New("either customer_id or customer_name is required")
	ErrCustomerNotFound      = errors.New("customer not found")
	ErrCustomerInactive      = errors.New("customer is inactive")
	ErrMaterialNotFound      = errors.New("material not found")
	ErrUoMNotFound           = errors.New("UoM not found")
	ErrEmptySalesItems       = errors.New("sale must contain at least one item")
	ErrInvalidSalesState     = errors.New("invalid sale status transition")
	ErrInvalidQuantity       = errors.New("quantity must be positive")
	ErrInvalidAmount         = errors.New("monetary amount cannot be negative")
	ErrDiscountExceedsTotal  = errors.New("discount cannot exceed subtotal")
	ErrPaymentExceedsBalance = errors.New("payment amount exceeds remaining balance")
	ErrInvalidPaymentMethod  = errors.New("invalid payment method")
	ErrCannotCancelWithPaid  = errors.New("cannot cancel sale that already has payments")
)
