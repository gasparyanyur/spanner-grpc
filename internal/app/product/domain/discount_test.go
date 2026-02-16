package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDiscount_Valid(t *testing.T) {
	start := time.Now()
	end := start.Add(24 * time.Hour)
	d, err := NewDiscount(20, start, end)
	require.NoError(t, err)
	assert.Equal(t, 20, d.Percentage())
	assert.True(t, d.IsValidAt(start.Add(time.Hour)))
	assert.False(t, d.IsValidAt(start.Add(-time.Hour)))
	assert.False(t, d.IsValidAt(end.Add(time.Hour)))
}

func TestNewDiscount_InvalidPercent(t *testing.T) {
	start := time.Now()
	end := start.Add(time.Hour)
	_, err := NewDiscount(0, start, end)
	assert.ErrorIs(t, err, ErrInvalidDiscountPercent)
	_, err = NewDiscount(101, start, end)
	assert.ErrorIs(t, err, ErrInvalidDiscountPercent)
}

func TestNewDiscount_InvalidPeriod(t *testing.T) {
	start := time.Now()
	end := start.Add(-time.Hour)
	_, err := NewDiscount(10, start, end)
	assert.ErrorIs(t, err, ErrInvalidDiscountPeriod)
}
