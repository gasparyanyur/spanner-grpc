package contracts

import (
	"context"
)

// ProductListItem represents a product in list results.
type ProductListItem struct {
	ID             string
	Name           string
	Description    string
	Category       string
	BasePriceNum   int64
	BasePriceDenom int64
	DiscountPct    *int
	DiscountStart  *string
	DiscountEnd    *string
	Status         string
	EffectiveNum   int64
	EffectiveDenom int64
}

// ProductReadModel provides query access to products.
type ProductReadModel interface {
	GetByID(ctx context.Context, id string) (*ProductListItem, error)
	List(ctx context.Context, filter ListFilter) ([]*ProductListItem, error)
}

// ListFilter for product listing.
type ListFilter struct {
	Category *string
	Status   *string
	Limit    int
	Offset   int
}
