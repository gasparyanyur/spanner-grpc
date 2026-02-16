package product

import (
	"context"

	pbv1 "test-task/proto/product/v1"
	"test-task/internal/app/product/contracts"
)

// ListProducts returns products with pagination and optional filters.
//
// Supports filtering by category and status. Defaults to active products.
// Limit caps results (default 50); offset enables pagination.
func (h *Handler) ListProducts(ctx context.Context, req *pbv1.ListProductsRequest) (*pbv1.ListProductsReply, error) {
	filter := contracts.ListFilter{
		Limit:  int(req.GetLimit()),
		Offset: int(req.GetOffset()),
	}
	if req.Category != nil {
		filter.Category = req.Category
	}
	if req.Status != nil {
		filter.Status = req.Status
	}
	if filter.Limit <= 0 {
		filter.Limit = 50
	}

	dtos, err := h.queries.ListProducts.Execute(ctx, filter)
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	products := make([]*pbv1.ProductSummary, len(dtos))
	for i, dto := range dtos {
		products[i] = ToProductSummary(dto)
	}

	return &pbv1.ListProductsReply{Products: products}, nil
}
