package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbv1 "test-task/proto/product/v1"
	archive_product "test-task/internal/app/product/usecases/archive_product"
)

// ArchiveProduct soft-deletes (archives) a product.
//
// Archived products are excluded from listings. Emits ProductArchivedEvent.
func (h *Handler) ArchiveProduct(ctx context.Context, req *pbv1.ArchiveProductRequest) (*pbv1.ArchiveProductReply, error) {
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.commands.ArchiveProduct.Execute(ctx, archive_product.Request{ProductID: req.GetProductId()}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pbv1.ArchiveProductReply{}, nil
}
