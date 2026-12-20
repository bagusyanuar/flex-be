package domain

import "errors"

var (
	ErrStockNotFound          = errors.New("stock record not found")
	ErrInsufficientStock      = errors.New("insufficient stock")
	ErrInvalidQuantity        = errors.New("quantity must be positive")
	ErrDecimalNotAllowed      = errors.New("decimal quantity is not allowed for this UoM")
	ErrInvalidUoMConversion   = errors.New("UoM conversion not configured for this material")
	ErrMaterialNotFound       = errors.New("material not found")
	ErrUoMNotFound            = errors.New("UoM not found")
	ErrAdjustmentNotFound     = errors.New("stock adjustment not found")
	ErrInvalidAdjustmentState = errors.New("invalid stock adjustment status transition")
	ErrOpnameNotFound         = errors.New("stock opname not found")
	ErrInvalidOpnameState     = errors.New("invalid stock opname status transition")
	ErrInvalidMovementType    = errors.New("invalid stock movement type")
	ErrEmptyOpnameItems       = errors.New("opname must contain at least one material")
	ErrInvalidDocumentNumber  = errors.New("reference number is required")
)
