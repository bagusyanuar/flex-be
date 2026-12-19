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
)
