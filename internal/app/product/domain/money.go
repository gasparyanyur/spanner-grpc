package domain

import "math/big"

// Money represents a monetary value using precise decimal arithmetic (big.Rat).
// Stored as numerator/denominator for exact representation (e.g., 1999/100 = $19.99).
type Money struct {
	value *big.Rat
}

// NewMoney creates Money from numerator and denominator.
// Example: NewMoney(1999, 100) = $19.99
func NewMoney(numerator, denominator int64) *Money {
	return &Money{
		value: big.NewRat(numerator, denominator),
	}
}

// NewMoneyFromRat creates Money from big.Rat.
func NewMoneyFromRat(r *big.Rat) *Money {
	if r == nil {
		return nil
	}
	return &Money{value: new(big.Rat).Set(r)}
}

// Numerator returns the numerator for storage.
func (m *Money) Numerator() int64 {
	if m == nil || m.value == nil {
		return 0
	}
	return m.value.Num().Int64()
}

// Denominator returns the denominator for storage.
func (m *Money) Denominator() int64 {
	if m == nil || m.value == nil {
		return 1
	}
	return m.value.Denom().Int64()
}

// Rat returns a copy of the underlying big.Rat for calculations.
func (m *Money) Rat() *big.Rat {
	if m == nil || m.value == nil {
		return big.NewRat(0, 1)
	}
	return new(big.Rat).Set(m.value)
}

// Add returns m + other.
func (m *Money) Add(other *Money) *Money {
	if m == nil || other == nil {
		return nil
	}
	sum := new(big.Rat).Add(m.value, other.value)
	return &Money{value: sum}
}

// Sub returns m - other.
func (m *Money) Sub(other *Money) *Money {
	if m == nil || other == nil {
		return nil
	}
	diff := new(big.Rat).Sub(m.value, other.value)
	return &Money{value: diff}
}

// Mul returns m * multiplier (big.Rat).
func (m *Money) Mul(multiplier *big.Rat) *Money {
	if m == nil || multiplier == nil {
		return nil
	}
	result := new(big.Rat).Mul(m.value, multiplier)
	return &Money{value: result}
}

// ApplyPercentDiscount returns price after discount (e.g., 20% off = multiply by 0.8).
func (m *Money) ApplyPercentDiscount(percent int) *Money {
	if m == nil || percent < 0 || percent > 100 {
		return nil
	}
	multiplier := big.NewRat(int64(100-percent), 100)
	return m.Mul(multiplier)
}

// Equal compares two Money values.
func (m *Money) Equal(other *Money) bool {
	if m == nil && other == nil {
		return true
	}
	if m == nil || other == nil {
		return false
	}
	return m.value.Cmp(other.value) == 0
}
