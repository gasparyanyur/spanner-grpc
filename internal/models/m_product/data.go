package m_product

import (
	"time"

	"cloud.google.com/go/spanner"
)

// Table name
const Table = "products"

// Data represents a product row for Spanner.
type Data struct {
	ProductID          string                `spanner:"product_id"`
	Name               string                `spanner:"name"`
	Description        spanner.NullString    `spanner:"description"`
	Category           string                `spanner:"category"`
	BasePriceNumerator int64                 `spanner:"base_price_numerator"`
	BasePriceDenom     int64                 `spanner:"base_price_denominator"`
	DiscountPercent    spanner.NullInt64     `spanner:"discount_percent"`
	DiscountStartDate  spanner.NullTime      `spanner:"discount_start_date"`
	DiscountEndDate    spanner.NullTime      `spanner:"discount_end_date"`
	Status             string                `spanner:"status"`
	CreatedAt          time.Time             `spanner:"created_at"`
	UpdatedAt          time.Time             `spanner:"updated_at"`
	ArchivedAt         spanner.NullTime      `spanner:"archived_at"`
}
