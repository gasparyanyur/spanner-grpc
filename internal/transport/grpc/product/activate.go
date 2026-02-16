package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbv1 "test-task/proto/product/v1"
	activate_product "test-task/internal/app/product/usecases/activate_product"
)

// ActivateProduct transitions a product from draft or inactive to active.
//
// Active products appear in listings and can receive discounts. Emits ProductActivatedEvent.
func (h *Handler) ActivateProduct(ctx context.Context, req *pbv1.ActivateProductRequest) (*pbv1.ActivateProductReply, error) {
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.commands.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: req.GetProductId()}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pbv1.ActivateProductReply{}, nil
}
