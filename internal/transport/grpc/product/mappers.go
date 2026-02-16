package product

import (
	pbv1 "test-task/proto/product/v1"
	get_product "test-task/internal/app/product/queries/get_product"
	list_products "test-task/internal/app/product/queries/list_products"
)

// ToGetProductReply maps get_product.DTO to proto GetProductReply.
func ToGetProductReply(dto *get_product.DTO) *pbv1.GetProductReply {
	if dto == nil {
		return nil
	}
	r := &pbv1.GetProductReply{
		ProductId:                 dto.ID,
		Name:                      dto.Name,
		Description:               dto.Description,
		Category:                  dto.Category,
		BasePriceNumerator:        dto.BasePriceNum,
		BasePriceDenominator:      dto.BasePriceDenom,
		EffectivePriceNumerator:   dto.EffectiveNum,
		EffectivePriceDenominator: dto.EffectiveDenom,
		Status:                    dto.Status,
	}
	if dto.DiscountPct != nil {
		pct := int32(*dto.DiscountPct)
		r.DiscountPercent = &pct
		r.DiscountStartDate = dto.DiscountStart
		r.DiscountEndDate = dto.DiscountEnd
	}
	return r
}

// ToProductSummary maps list_products.DTO to proto ProductSummary.
func ToProductSummary(dto *list_products.DTO) *pbv1.ProductSummary {
	if dto == nil {
		return nil
	}
	s := &pbv1.ProductSummary{
		ProductId:                 dto.ID,
		Name:                      dto.Name,
		Description:               dto.Description,
		Category:                  dto.Category,
		BasePriceNumerator:        dto.BasePriceNum,
		BasePriceDenominator:      dto.BasePriceDenom,
		EffectivePriceNumerator:   dto.EffectiveNum,
		EffectivePriceDenominator: dto.EffectiveDenom,
		Status:                    dto.Status,
	}
	if dto.DiscountPct != nil {
		pct := int32(*dto.DiscountPct)
		s.DiscountPercent = &pct
	}
	return s
}
