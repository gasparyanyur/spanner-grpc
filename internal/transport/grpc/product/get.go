package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbv1 "test-task/proto/product/v1"
)

// GetProduct returns a product by ID with its current effective price.
//
// Effective price applies any active discount. Returns NotFound if product does not exist.
func (h *Handler) GetProduct(ctx context.Context, req *pbv1.GetProductRequest) (*pbv1.GetProductReply, error) {
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	dto, err := h.queries.GetProduct.Execute(ctx, req.GetProductId())
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return ToGetProductReply(dto), nil
}
