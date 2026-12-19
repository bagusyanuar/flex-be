package domain

import "errors"

var (
	ErrInvalidStatus = errors.New("invalid status")

	ErrCategoryNotFound          = errors.New("category not found")
	ErrCategoryCodeAlreadyExists = errors.New("category code already in use")
	ErrCategoryParentNotFound    = errors.New("parent category not found")
	ErrCategoryCircularParent    = errors.New("circular category parent reference is not allowed")
	ErrCategoryInUse             = errors.New("category is currently in use")

	ErrBrandNotFound          = errors.New("brand not found")
	ErrBrandCodeAlreadyExists = errors.New("brand code already in use")
	ErrBrandInUse             = errors.New("brand is currently in use")

	ErrProductNotFound          = errors.New("product not found")
	ErrProductCodeAlreadyExists = errors.New("product code already in use")
	ErrInvalidMaterialType      = errors.New("invalid material type")
	ErrProductInUse             = errors.New("product is currently in use by active materials")
	ErrProductTypeLocked        = errors.New("material_type cannot be changed after variants have transactions")

	ErrMaterialNotFound         = errors.New("material not found")
	ErrMaterialSKUAlreadyExists = errors.New("material sku already in use")
	ErrMaterialInUse            = errors.New("material has existing stock or transactions")
	ErrBaseUoMLocked            = errors.New("base_uom_id cannot be changed after material has stock or transactions")
	ErrUoMNotFound              = errors.New("uom not found")
	ErrUoMInactive              = errors.New("uom is inactive")
	ErrDecimalNotAllowed        = errors.New("decimal quantity is not allowed for this uom")
	ErrInvalidConversionFactor  = errors.New("conversion_factor must be greater than zero")
	ErrDuplicateConversionUoM   = errors.New("duplicate uom in conversions")
	ErrConversionSameAsBaseUoM  = errors.New("conversion uom cannot be the same as base_uom_id")
	ErrMultipleDefaultPurchase  = errors.New("at most one conversion can be marked as default purchase")
	ErrMultipleDefaultSales     = errors.New("at most one conversion can be marked as default sales")
	ErrInvalidSpecValue         = errors.New("specification numeric values must be greater than zero")
)
