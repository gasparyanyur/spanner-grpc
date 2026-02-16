package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbv1 "test-task/proto/product/v1"
	update_product "test-task/internal/app/product/usecases/update_product"
)

// UpdateProduct updates product details (name, description, category).
//
// Product must exist and not be archived. Emits ProductUpdatedEvent on success.
func (h *Handler) UpdateProduct(ctx context.Context, req *pbv1.UpdateProductRequest) (*pbv1.UpdateProductReply, error) {
	if err := validateUpdateRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	appReq := update_product.Request{
		ProductID:   req.GetProductId(),
		Name:        req.GetName(),
		Description: req.GetDescription(),
		Category:    req.GetCategory(),
	}

	if err := h.commands.UpdateProduct.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pbv1.UpdateProductReply{}, nil
}

func validateUpdateRequest(req *pbv1.UpdateProductRequest) error {
	if req.GetProductId() == "" {
		return ErrProductIDRequired
	}
	if req.GetName() == "" {
		return ErrNameRequired
	}
	if req.GetCategory() == "" {
		return ErrCategoryRequired
	}
	return nil
}
