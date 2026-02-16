package domain

import "time"

// Discount is a value object representing a percentage-based discount with validity period.
type Discount struct {
	percent    int
	startDate  time.Time
	endDate    time.Time
}

// NewDiscount creates a Discount. Percent must be 1-100.
func NewDiscount(percent int, startDate, endDate time.Time) (*Discount, error) {
	if percent < 1 || percent > 100 {
		return nil, ErrInvalidDiscountPercent
	}
	if !endDate.After(startDate) {
		return nil, ErrInvalidDiscountPeriod
	}
	return &Discount{
		percent:   percent,
		startDate: startDate,
		endDate:   endDate,
	}, nil
}

// Percentage returns the discount percentage (1-100).
func (d *Discount) Percentage() int {
	if d == nil {
		return 0
	}
	return d.percent
}

// StartDate returns when the discount becomes active.
func (d *Discount) StartDate() time.Time {
	if d == nil {
		return time.Time{}
	}
	return d.startDate
}

// EndDate returns when the discount expires.
func (d *Discount) EndDate() time.Time {
	if d == nil {
		return time.Time{}
	}
	return d.endDate
}

// IsValidAt returns true if the discount is active at the given time.
func (d *Discount) IsValidAt(t time.Time) bool {
	if d == nil {
		return false
	}
	return !t.Before(d.startDate) && !t.After(d.endDate)
}
