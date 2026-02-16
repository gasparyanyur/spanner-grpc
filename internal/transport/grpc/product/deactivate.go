package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbv1 "test-task/proto/product/v1"
	deactivate_product "test-task/internal/app/product/usecases/deactivate_product"
)

// DeactivateProduct sets product status to inactive.
//
// Inactive products do not appear in active listings and cannot receive discounts. Emits ProductDeactivatedEvent.
func (h *Handler) DeactivateProduct(ctx context.Context, req *pbv1.DeactivateProductRequest) (*pbv1.DeactivateProductReply, error) {
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.commands.DeactivateProduct.Execute(ctx, deactivate_product.Request{ProductID: req.GetProductId()}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pbv1.DeactivateProductReply{}, nil
}
