package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbv1 "test-task/proto/product/v1"
	remove_discount "test-task/internal/app/product/usecases/remove_discount"
)

// RemoveDiscount removes the current discount from an active product.
//
// Product must be active. Idempotent if no discount exists. Emits DiscountRemovedEvent.
func (h *Handler) RemoveDiscount(ctx context.Context, req *pbv1.RemoveDiscountRequest) (*pbv1.RemoveDiscountReply, error) {
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.commands.RemoveDiscount.Execute(ctx, remove_discount.Request{ProductID: req.GetProductId()}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pbv1.RemoveDiscountReply{}, nil
}
