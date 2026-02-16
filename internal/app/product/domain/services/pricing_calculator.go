package services

import (
	"time"

	"test-task/internal/app/product/domain"
)

// PricingCalculator is a domain service for computing effective prices.
type PricingCalculator struct{}

// EffectivePrice calculates the current effective price for a product at the given time.
// Uses base price and applies discount if valid at 'now'.
func (PricingCalculator) EffectivePrice(product *domain.Product, now time.Time) *domain.Money {
	if product == nil || product.BasePrice() == nil {
		return nil
	}

	discount := product.Discount()
	if discount == nil || !discount.IsValidAt(now) {
		return domain.NewMoneyFromRat(product.BasePrice().Rat())
	}

	return product.BasePrice().ApplyPercentDiscount(discount.Percentage())
}
