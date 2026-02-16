package product

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbv1 "test-task/proto/product/v1"
	apply_discount "test-task/internal/app/product/usecases/apply_discount"
)

// ApplyDiscount applies a percentage-based discount to an active product.
//
// Only one active discount per product. Percent 1-100. Start/end dates in RFC3339.
// Product must be active. Replaces any existing discount. Emits DiscountAppliedEvent.
func (h *Handler) ApplyDiscount(ctx context.Context, req *pbv1.ApplyDiscountRequest) (*pbv1.ApplyDiscountReply, error) {
	if err := validateApplyDiscountRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	startDate, err := time.Parse(time.RFC3339, req.GetStartDate())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid start_date format, use RFC3339")
	}
	endDate, err := time.Parse(time.RFC3339, req.GetEndDate())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid end_date format, use RFC3339")
	}

	appReq := apply_discount.Request{
		ProductID: req.GetProductId(),
		Percent:   int(req.GetPercent()),
		StartDate: startDate,
		EndDate:   endDate,
	}

	if err := h.commands.ApplyDiscount.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pbv1.ApplyDiscountReply{}, nil
}

func validateApplyDiscountRequest(req *pbv1.ApplyDiscountRequest) error {
	if req.GetProductId() == "" {
		return ErrProductIDRequired
	}
	if req.GetPercent() < 1 || req.GetPercent() > 100 {
		return ErrInvalidDiscountPercent
	}
	if req.GetStartDate() == "" || req.GetEndDate() == "" {
		return ErrDiscountDatesRequired
	}
	return nil
}
