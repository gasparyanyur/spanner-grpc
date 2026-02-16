package repo

import (
	"context"
	"time"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	m_product "test-task/internal/models/m_product"
	"test-task/internal/app/product/contracts"
	"test-task/internal/app/product/domain"
	"test-task/internal/app/product/domain/services"
)

// ProductReadModel implements contracts.ProductReadModel using Spanner.
type ProductReadModel struct {
	client *spanner.Client
}

// NewProductReadModel creates a new ProductReadModel.
func NewProductReadModel(client *spanner.Client) *ProductReadModel {
	return &ProductReadModel{client: client}
}

// GetByID returns a product with effective price.
func (r *ProductReadModel) GetByID(ctx context.Context, id string) (*contracts.ProductListItem, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.Table,
		spanner.Key{id},
		[]string{
			m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
			m_product.BasePriceNumerator, m_product.BasePriceDenom,
			m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
			m_product.Status,
		},
	)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}

	var d m_product.Data
	if err := row.ToStruct(&d); err != nil {
		return nil, err
	}

	return r.toListItem(&d, time.Now())
}

// List returns products with optional filters.
func (r *ProductReadModel) List(ctx context.Context, filter contracts.ListFilter) ([]*contracts.ProductListItem, error) {
	// Default: active products only
	status := "active"
	if filter.Status != nil {
		status = *filter.Status
	}
	limit := 50
	if filter.Limit > 0 {
		limit = filter.Limit
	}
	offset := 0
	if filter.Offset > 0 {
		offset = filter.Offset
	}

	var stmt spanner.Statement
	if filter.Category != nil {
		stmt = spanner.Statement{
			SQL: `SELECT product_id, name, description, category, base_price_numerator, base_price_denominator,
				discount_percent, discount_start_date, discount_end_date, status
				FROM products
				WHERE category = @category AND status = @status AND archived_at IS NULL
				ORDER BY product_id
				LIMIT @limit OFFSET @offset`,
			Params: map[string]interface{}{
				"category": *filter.Category,
				"status":   status,
				"limit":    limit,
				"offset":   offset,
			},
		}
	} else {
		stmt = spanner.Statement{
			SQL: `SELECT product_id, name, description, category, base_price_numerator, base_price_denominator,
				discount_percent, discount_start_date, discount_end_date, status
				FROM products
				WHERE status = @status AND archived_at IS NULL
				ORDER BY product_id
				LIMIT @limit OFFSET @offset`,
			Params: map[string]interface{}{
				"status": status,
				"limit":  limit,
				"offset": offset,
			},
		}
	}

	iter := r.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	now := time.Now()
	var result []*contracts.ProductListItem
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var d m_product.Data
		if err := row.ToStruct(&d); err != nil {
			return nil, err
		}

		item, err := r.toListItem(&d, now)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}

	return result, nil
}

func (r *ProductReadModel) toListItem(d *m_product.Data, now time.Time) (*contracts.ProductListItem, error) {
	basePrice := domain.NewMoney(d.BasePriceNumerator, d.BasePriceDenom)

	var discount *domain.Discount
	if d.DiscountPercent.Valid && d.DiscountStartDate.Valid && d.DiscountEndDate.Valid {
		var err error
		discount, err = domain.NewDiscount(int(d.DiscountPercent.Int64), d.DiscountStartDate.Time, d.DiscountEndDate.Time)
		if err != nil {
			return nil, err
		}
	}

	prod := domain.ReconstituteProduct(
		d.ProductID, d.Name, d.Description.StringVal, d.Category,
		basePrice, discount, domain.ProductStatus(d.Status),
		d.CreatedAt, d.UpdatedAt, nil,
	)

	calc := services.PricingCalculator{}
	effectivePrice := calc.EffectivePrice(prod, now)

	item := &contracts.ProductListItem{
		ID:             d.ProductID,
		Name:           d.Name,
		Description:    d.Description.StringVal,
		Category:       d.Category,
		BasePriceNum:   d.BasePriceNumerator,
		BasePriceDenom: d.BasePriceDenom,
		Status:         d.Status,
		EffectiveNum:   effectivePrice.Numerator(),
		EffectiveDenom: effectivePrice.Denominator(),
	}

	if discount != nil {
		pct := discount.Percentage()
		item.DiscountPct = &pct
		s, e := discount.StartDate().Format(time.RFC3339), discount.EndDate().Format(time.RFC3339)
		item.DiscountStart = &s
		item.DiscountEnd = &e
	}

	return item, nil
}
