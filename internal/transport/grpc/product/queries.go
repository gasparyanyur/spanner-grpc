package product

import (
	"context"

	"test-task/internal/app/product/contracts"
	get_product "test-task/internal/app/product/queries/get_product"
	list_products "test-task/internal/app/product/queries/list_products"
)

type getProductQuery struct {
	q *get_product.Query
}

func (q *getProductQuery) Execute(ctx context.Context, productID string) (*get_product.DTO, error) {
	return q.q.Execute(ctx, productID)
}

type listProductsQuery struct {
	q *list_products.Query
}

func (q *listProductsQuery) Execute(ctx context.Context, filter contracts.ListFilter) ([]*list_products.DTO, error) {
	return q.q.Execute(ctx, filter)
}

// NewQueries creates the Queries struct.
func NewQueries(get *get_product.Query, list *list_products.Query) Queries {
	return Queries{
		GetProduct:   &getProductQuery{q: get},
		ListProducts: &listProductsQuery{q: list},
	}
}
