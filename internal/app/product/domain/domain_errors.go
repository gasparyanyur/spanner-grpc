package domain

import "errors"

var (
	ErrProductNotFound       = errors.New("product not found")
	ErrProductNotActive      = errors.New("product is not active")
	ErrProductAlreadyActive  = errors.New("product is already active")
	ErrProductAlreadyArchived = errors.New("product is already archived")
	ErrInvalidDiscountPercent = errors.New("discount percent must be between 1 and 100")
	ErrInvalidDiscountPeriod  = errors.New("discount end date must be after start date")
	ErrDiscountAlreadyActive  = errors.New("product already has an active discount")
	ErrInvalidName            = errors.New("product name cannot be empty")
	ErrInvalidCategory        = errors.New("product category cannot be empty")
	ErrInvalidBasePrice       = errors.New("base price must be positive")
)
