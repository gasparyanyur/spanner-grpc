package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMoney_ApplyPercentDiscount(t *testing.T) {
	// $19.99 = 1999/100
	m := NewMoney(1999, 100)
	discounted := m.ApplyPercentDiscount(20) // 20% off
	require.NotNil(t, discounted)
	// 19.99 * 0.8 = 15.992 (stored as reduced fraction, e.g. 1999/125)
	expected := NewMoney(15992, 1000) // 15.992
	assert.True(t, discounted.Equal(expected))
}

func TestMoney_Equal(t *testing.T) {
	m1 := NewMoney(1999, 100)
	m2 := NewMoney(1999, 100)
	m3 := NewMoney(2000, 100)
	assert.True(t, m1.Equal(m2))
	assert.False(t, m1.Equal(m3))
	assert.False(t, m1.Equal(nil))
}

func TestMoney_AddSub(t *testing.T) {
	m1 := NewMoney(100, 1)
	m2 := NewMoney(50, 1)
	sum := m1.Add(m2)
	require.NotNil(t, sum)
	assert.Equal(t, int64(150), sum.Numerator())

	diff := m1.Sub(m2)
	require.NotNil(t, diff)
	assert.Equal(t, int64(50), diff.Numerator())
}
