package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbv1 "test-task/proto/product/v1"
	create_product "test-task/internal/app/product/usecases/create_product"
)

// CreateProduct creates a new product in the catalog.
//
// Validates name, category, and base price. Products are created in draft status
// and must be activated before they appear in active listings. Emits ProductCreatedEvent.
func (h *Handler) CreateProduct(ctx context.Context, req *pbv1.CreateProductRequest) (*pbv1.CreateProductReply, error) {
	if err := validateCreateRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	appReq := create_product.Request{
		Name:              req.GetName(),
		Description:       req.GetDescription(),
		Category:          req.GetCategory(),
		BasePriceNum:      req.GetBasePriceNumerator(),
		BasePriceDenom:    req.GetBasePriceDenominator(),
	}
	if appReq.BasePriceDenom == 0 {
		appReq.BasePriceDenom = 1
	}

	productID, err := h.commands.CreateProduct.Execute(ctx, appReq)
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pbv1.CreateProductReply{ProductId: productID}, nil
}

func validateCreateRequest(req *pbv1.CreateProductRequest) error {
	if req.GetName() == "" {
		return ErrNameRequired
	}
	if req.GetCategory() == "" {
		return ErrCategoryRequired
	}
	if req.GetBasePriceNumerator() <= 0 || req.GetBasePriceDenominator() <= 0 {
		return ErrInvalidBasePrice
	}
	return nil
}
