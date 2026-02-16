package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"test-task/internal/app/product/domain"
)

func TestPricingCalculator_EffectivePrice_NoDiscount(t *testing.T) {
	calc := PricingCalculator{}
	basePrice := domain.NewMoney(1999, 100)
	p := domain.ReconstituteProduct("id", "x", "", "cat", basePrice, nil, domain.ProductStatusActive, time.Now(), time.Now(), nil)
	effective := calc.EffectivePrice(p, time.Now())
	assert.NotNil(t, effective)
	assert.Equal(t, int64(1999), effective.Numerator())
	assert.Equal(t, int64(100), effective.Denominator())
}

func TestPricingCalculator_EffectivePrice_WithDiscount(t *testing.T) {
	calc := PricingCalculator{}
	basePrice := domain.NewMoney(10000, 100) // $100
	discount, _ := domain.NewDiscount(20, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	p := domain.ReconstituteProduct("id", "x", "", "cat", basePrice, discount, domain.ProductStatusActive, time.Now(), time.Now(), nil)
	effective := calc.EffectivePrice(p, time.Now())
	assert.NotNil(t, effective)
	// 20% off $100 = $80 (may be 8000/100 or 80/1 depending on reduction)
	expected := domain.NewMoney(80, 1)
	assert.True(t, effective.Equal(expected), "expected $80, got %d/%d", effective.Numerator(), effective.Denominator())
}
