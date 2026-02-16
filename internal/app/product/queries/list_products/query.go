package list_products

import (
	"context"

	"test-task/internal/app/product/contracts"
)

// Query lists products with optional filters.
type Query struct {
	readModel contracts.ProductReadModel
}

// NewQuery creates a new list products query.
func NewQuery(rm contracts.ProductReadModel) *Query {
	return &Query{readModel: rm}
}

// Execute returns the list of product DTOs.
func (q *Query) Execute(ctx context.Context, filter contracts.ListFilter) ([]*DTO, error) {
	items, err := q.readModel.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	result := make([]*DTO, len(items))
	for i, item := range items {
		result[i] = toDTO(item)
	}
	return result, nil
}
