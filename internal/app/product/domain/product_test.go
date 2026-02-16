package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProduct_Valid(t *testing.T) {
	now := time.Now()
	basePrice := NewMoney(1999, 100)
	p, err := NewProduct("Widget", "A widget", "electronics", basePrice, now)
	require.NoError(t, err)
	assert.NotEmpty(t, p.ID())
	assert.Equal(t, "Widget", p.Name())
	assert.Equal(t, ProductStatusDraft, p.Status())
	assert.Len(t, p.DomainEvents(), 1)
}

func TestNewProduct_InvalidName(t *testing.T) {
	_, err := NewProduct("", "desc", "cat", NewMoney(100, 1), time.Now())
	assert.ErrorIs(t, err, ErrInvalidName)
}

func TestProduct_ApplyDiscount_RequiresActive(t *testing.T) {
	p := mustCreateProduct(t)
	discount, _ := NewDiscount(10, time.Now(), time.Now().Add(time.Hour))
	err := p.ApplyDiscount(discount, time.Now())
	assert.ErrorIs(t, err, ErrProductNotActive)
}

func TestProduct_ActivateDeactivate(t *testing.T) {
	p := mustCreateProduct(t)
	assert.NoError(t, p.Activate(time.Now()))
	assert.Equal(t, ProductStatusActive, p.Status())

	assert.NoError(t, p.Deactivate(time.Now()))
	assert.Equal(t, ProductStatusInactive, p.Status())
}

func mustCreateProduct(t *testing.T) *Product {
	t.Helper()
	p, err := NewProduct("Test", "", "cat", NewMoney(100, 1), time.Now())
	require.NoError(t, err)
	return p
}
