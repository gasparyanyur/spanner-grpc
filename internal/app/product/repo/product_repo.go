package repo

import (
	"context"
	"time"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	m_product "test-task/internal/models/m_product"
	"test-task/internal/app/product/domain"
)

// ProductRepo implements contracts.ProductRepo.
type ProductRepo struct {
	client *spanner.Client
}

// NewProductRepo creates a new ProductRepo.
func NewProductRepo(client *spanner.Client) *ProductRepo {
	return &ProductRepo{client: client}
}

// InsertMut returns a mutation to insert a product. Nil if nothing to insert.
func (r *ProductRepo) InsertMut(p *domain.Product) *spanner.Mutation {
	if p == nil {
		return nil
	}

	desc := spanner.NullString{StringVal: p.Description(), Valid: p.Description() != ""}
	var discountPct spanner.NullInt64
	var discountStart, discountEnd spanner.NullTime
	if d := p.Discount(); d != nil {
		discountPct = spanner.NullInt64{Int64: int64(d.Percentage()), Valid: true}
		discountStart = spanner.NullTime{Time: d.StartDate(), Valid: true}
		discountEnd = spanner.NullTime{Time: d.EndDate(), Valid: true}
	}
	var archivedAt spanner.NullTime
	if a := p.ArchivedAt(); a != nil {
		archivedAt = spanner.NullTime{Time: *a, Valid: true}
	}

	return spanner.InsertOrUpdate(m_product.Table,
		[]string{
			m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
			m_product.BasePriceNumerator, m_product.BasePriceDenom,
			m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
			m_product.Status, m_product.CreatedAt, m_product.UpdatedAt, m_product.ArchivedAt,
		},
		[]interface{}{
			p.ID(), p.Name(), desc, p.Category(),
			p.BasePrice().Numerator(), p.BasePrice().Denominator(),
			discountPct, discountStart, discountEnd,
			string(p.Status()), p.CreatedAt(), p.UpdatedAt(), archivedAt,
		},
	)
}

// UpdateMut returns a mutation to update a product based on change tracker. Nil if no changes.
func (r *ProductRepo) UpdateMut(p *domain.Product) *spanner.Mutation {
	if p == nil {
		return nil
	}

	updates := make(map[string]interface{})

	if p.Changes().Dirty(domain.FieldName) {
		updates[m_product.Name] = p.Name()
	}
	if p.Changes().Dirty(domain.FieldDescription) {
		updates[m_product.Description] = spanner.NullString{StringVal: p.Description(), Valid: p.Description() != ""}
	}
	if p.Changes().Dirty(domain.FieldCategory) {
		updates[m_product.Category] = p.Category()
	}
	if p.Changes().Dirty(domain.FieldBasePrice) && p.BasePrice() != nil {
		updates[m_product.BasePriceNumerator] = p.BasePrice().Numerator()
		updates[m_product.BasePriceDenom] = p.BasePrice().Denominator()
	}
	if p.Changes().Dirty(domain.FieldDiscount) {
		if d := p.Discount(); d != nil {
			updates[m_product.DiscountPercent] = spanner.NullInt64{Int64: int64(d.Percentage()), Valid: true}
			updates[m_product.DiscountStartDate] = spanner.NullTime{Time: d.StartDate(), Valid: true}
			updates[m_product.DiscountEndDate] = spanner.NullTime{Time: d.EndDate(), Valid: true}
		} else {
			updates[m_product.DiscountPercent] = spanner.NullInt64{Valid: false}
			updates[m_product.DiscountStartDate] = spanner.NullTime{Valid: false}
			updates[m_product.DiscountEndDate] = spanner.NullTime{Valid: false}
		}
	}
	if p.Changes().Dirty(domain.FieldStatus) || p.Changes().Dirty(domain.FieldArchivedAt) {
		updates[m_product.Status] = string(p.Status())
		updates[m_product.UpdatedAt] = p.UpdatedAt()
		if a := p.ArchivedAt(); a != nil {
			updates[m_product.ArchivedAt] = spanner.NullTime{Time: *a, Valid: true}
		} else {
			updates[m_product.ArchivedAt] = spanner.NullTime{Valid: false}
		}
	}

	if len(updates) == 0 {
		return nil
	}

	// Ensure updated_at is always set on any update
	updates[m_product.UpdatedAt] = p.UpdatedAt()

	// product_id required for Update to identify row
	cols := []string{m_product.ProductID}
	vals := []interface{}{p.ID()}
	colOrder := []string{
		m_product.Name, m_product.Description, m_product.Category,
		m_product.BasePriceNumerator, m_product.BasePriceDenom,
		m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
		m_product.Status, m_product.UpdatedAt, m_product.ArchivedAt,
	}
	for _, col := range colOrder {
		if v, ok := updates[col]; ok {
			cols = append(cols, col)
			vals = append(vals, v)
		}
	}

	return spanner.Update(m_product.Table, cols, vals)
}

// GetByID loads a product by ID.
func (r *ProductRepo) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.Table,
		spanner.Key{id},
		[]string{
			m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
			m_product.BasePriceNumerator, m_product.BasePriceDenom,
			m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
			m_product.Status, m_product.CreatedAt, m_product.UpdatedAt, m_product.ArchivedAt,
		},
	)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}

	var data m_product.Data
	if err := row.ToStruct(&data); err != nil {
		return nil, err
	}

	return mapDataToProduct(&data)
}

func mapDataToProduct(d *m_product.Data) (*domain.Product, error) {
	basePrice := domain.NewMoney(d.BasePriceNumerator, d.BasePriceDenom)

	var discount *domain.Discount
	if d.DiscountPercent.Valid && d.DiscountStartDate.Valid && d.DiscountEndDate.Valid {
		var err error
		discount, err = domain.NewDiscount(int(d.DiscountPercent.Int64), d.DiscountStartDate.Time, d.DiscountEndDate.Time)
		if err != nil {
			return nil, err
		}
	}

	var archivedAt *time.Time
	if d.ArchivedAt.Valid {
		t := d.ArchivedAt.Time
		archivedAt = &t
	}

	return domain.ReconstituteProduct(
		d.ProductID, d.Name, d.Description.StringVal, d.Category,
		basePrice, discount, domain.ProductStatus(d.Status),
		d.CreatedAt, d.UpdatedAt, archivedAt,
	), nil
}

