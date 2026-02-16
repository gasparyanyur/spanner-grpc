package contracts

import (
	"context"

	"cloud.google.com/go/spanner"
	"test-task/internal/app/product/domain"
)

// ProductRepo defines the product repository interface.
// Repositories return mutations; they do NOT apply them.
type ProductRepo interface {
	InsertMut(product *domain.Product) *spanner.Mutation
	UpdateMut(product *domain.Product) *spanner.Mutation
	GetByID(ctx context.Context, id string) (*domain.Product, error)
}
