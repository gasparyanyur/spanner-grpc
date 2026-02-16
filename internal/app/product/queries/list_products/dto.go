package list_products

import "test-task/internal/app/product/contracts"

// DTO for list product item.
type DTO struct {
	ID             string
	Name           string
	Description    string
	Category       string
	BasePriceNum   int64
	BasePriceDenom int64
	EffectiveNum   int64
	EffectiveDenom int64
	DiscountPct    *int
	Status         string
}

func toDTO(item *contracts.ProductListItem) *DTO {
	if item == nil {
		return nil
	}
	return &DTO{
		ID:             item.ID,
		Name:           item.Name,
		Description:    item.Description,
		Category:       item.Category,
		BasePriceNum:   item.BasePriceNum,
		BasePriceDenom: item.BasePriceDenom,
		EffectiveNum:   item.EffectiveNum,
		EffectiveDenom: item.EffectiveDenom,
		DiscountPct:    item.DiscountPct,
		Status:         item.Status,
	}
}
