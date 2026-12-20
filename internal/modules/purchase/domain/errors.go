package domain

import "errors"

var (
	ErrPurchaseNotFound       = errors.New("purchase not found")
	ErrSupplierRequired       = errors.New("either supplier_id or supplier_name is required")
	ErrSupplierNotFound       = errors.New("supplier not found")
	ErrSupplierInactive       = errors.New("supplier is inactive")
	ErrMaterialNotFound       = errors.New("material not found")
	ErrUoMNotFound            = errors.New("UoM not found")
	ErrEmptyPurchaseItems     = errors.New("purchase must contain at least one item")
	ErrInvalidPurchaseState   = errors.New("invalid purchase status transition")
	ErrInvalidQuantity        = errors.New("quantity must be positive")
	ErrInvalidAmount          = errors.New("monetary amount cannot be negative")
	ErrDiscountExceedsTotal   = errors.New("discount cannot exceed subtotal")
	ErrPaymentExceedsBalance  = errors.New("payment amount exceeds remaining balance")
	ErrInvalidPaymentMethod   = errors.New("invalid payment method")
	ErrCannotCancelWithPaid   = errors.New("cannot cancel purchase that already has payments")
	ErrInsufficientStockVoid  = errors.New("insufficient current stock to void this purchase")
)
