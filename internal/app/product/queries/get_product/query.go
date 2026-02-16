package get_product

import (
	"context"

	"test-task/internal/app/product/contracts"
)

// Query fetches a product by ID with effective price.
type Query struct {
	readModel contracts.ProductReadModel
}

// NewQuery creates a new get product query.
func NewQuery(rm contracts.ProductReadModel) *Query {
	return &Query{readModel: rm}
}

// Execute returns the product DTO or error.
func (q *Query) Execute(ctx context.Context, productID string) (*DTO, error) {
	item, err := q.readModel.GetByID(ctx, productID)
	if err != nil {
		return nil, err
	}
	return toDTO(item), nil
}
