package domain

import (
	"time"

	"github.com/google/uuid"
)

// ProductStatus represents the lifecycle state of a product.
type ProductStatus string

const (
	ProductStatusDraft     ProductStatus = "draft"
	ProductStatusActive    ProductStatus = "active"
	ProductStatusInactive  ProductStatus = "inactive"
	ProductStatusArchived  ProductStatus = "archived"
)

// Product is the aggregate root for product management.
type Product struct {
	id          string
	name        string
	description string
	category    string
	basePrice   *Money
	discount    *Discount
	status      ProductStatus
	createdAt   time.Time
	updatedAt   time.Time
	archivedAt  *time.Time
	changes     *ChangeTracker
	events      []DomainEvent
}

// NewProduct creates a new product (constructor validates and emits ProductCreatedEvent).
func NewProduct(name, description, category string, basePrice *Money, now time.Time) (*Product, error) {
	if name == "" {
		return nil, ErrInvalidName
	}
	if category == "" {
		return nil, ErrInvalidCategory
	}
	if basePrice == nil || basePrice.Numerator() <= 0 {
		return nil, ErrInvalidBasePrice
	}

	id := uuid.New().String()
	p := &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		status:      ProductStatusDraft,
		createdAt:   now,
		updatedAt:   now,
		changes:     NewChangeTracker(),
		events:      []DomainEvent{},
	}

	// All fields are "dirty" on create
	for _, f := range []string{FieldName, FieldDescription, FieldCategory, FieldBasePrice, FieldStatus} {
		p.changes.MarkDirty(f)
	}

	p.events = append(p.events, &ProductCreatedEvent{
		ProductID:   id,
		Name:        name,
		Description: description,
		Category:    category,
		BasePrice:   basePrice,
		OccurredAt_: now,
	})

	return p, nil
}

// ReconstituteProduct reconstructs an aggregate from persistence (no validation, no events).
func ReconstituteProduct(id, name, description, category string, basePrice *Money, discount *Discount,
	status ProductStatus, createdAt, updatedAt time.Time, archivedAt *time.Time) *Product {
	return &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		discount:    discount,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		archivedAt:  archivedAt,
		changes:     NewChangeTracker(),
		events:      []DomainEvent{},
	}
}

// ID returns the product identifier.
func (p *Product) ID() string { return p.id }

// Name returns the product name.
func (p *Product) Name() string { return p.name }

// Description returns the product description.
func (p *Product) Description() string { return p.description }

// Category returns the product category.
func (p *Product) Category() string { return p.category }

// BasePrice returns the product base price.
func (p *Product) BasePrice() *Money { return p.basePrice }

// Discount returns the current discount (may be nil).
func (p *Product) Discount() *Discount { return p.discount }

// Status returns the product status.
func (p *Product) Status() ProductStatus { return p.status }

// CreatedAt returns creation timestamp.
func (p *Product) CreatedAt() time.Time { return p.createdAt }

// UpdatedAt returns last update timestamp.
func (p *Product) UpdatedAt() time.Time { return p.updatedAt }

// ArchivedAt returns archive timestamp (nil if not archived).
func (p *Product) ArchivedAt() *time.Time { return p.archivedAt }

// Changes returns the change tracker.
func (p *Product) Changes() *ChangeTracker { return p.changes }

// DomainEvents returns and clears captured domain events.
func (p *Product) DomainEvents() []DomainEvent {
	events := p.events
	p.events = nil
	return events
}

// Update updates product details (name, description, category).
func (p *Product) Update(name, description, category string, now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}
	if name == "" {
		return ErrInvalidName
	}
	if category == "" {
		return ErrInvalidCategory
	}

	changed := false
	if name != p.name {
		p.name = name
		p.changes.MarkDirty(FieldName)
		changed = true
	}
	if description != p.description {
		p.description = description
		p.changes.MarkDirty(FieldDescription)
		changed = true
	}
	if category != p.category {
		p.category = category
		p.changes.MarkDirty(FieldCategory)
		changed = true
	}

	if changed {
		p.updatedAt = now
		p.changes.MarkDirty(FieldStatus) // updated_at is part of persist
		p.events = append(p.events, &ProductUpdatedEvent{
			ProductID:   p.id,
			Name:        p.name,
			Description: p.description,
			Category:    p.category,
			OccurredAt_: now,
		})
	}

	return nil
}

// Activate activates the product.
func (p *Product) Activate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}
	if p.status == ProductStatusActive {
		return ErrProductAlreadyActive
	}

	p.status = ProductStatusActive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductActivatedEvent{
		ProductID:   p.id,
		OccurredAt_: now,
	})
	return nil
}

// Deactivate deactivates the product.
func (p *Product) Deactivate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}
	if p.status == ProductStatusInactive {
		return nil // idempotent
	}

	p.status = ProductStatusInactive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductDeactivatedEvent{
		ProductID:   p.id,
		OccurredAt_: now,
	})
	return nil
}

// ApplyDiscount applies a percentage-based discount. Only one active discount per product.
func (p *Product) ApplyDiscount(discount *Discount, now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}
	if discount == nil {
		return ErrInvalidDiscountPercent
	}
	if !discount.IsValidAt(now) {
		return ErrInvalidDiscountPeriod
	}

	p.discount = discount
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &DiscountAppliedEvent{
		ProductID:   p.id,
		Percent:     discount.Percentage(),
		StartDate:   discount.StartDate(),
		EndDate:     discount.EndDate(),
		OccurredAt_: now,
	})
	return nil
}

// RemoveDiscount removes the current discount.
func (p *Product) RemoveDiscount(now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}
	if p.discount == nil {
		return nil // idempotent
	}

	p.discount = nil
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &DiscountRemovedEvent{
		ProductID:   p.id,
		OccurredAt_: now,
	})
	return nil
}

// Archive soft-deletes the product.
func (p *Product) Archive(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}

	p.status = ProductStatusArchived
	p.archivedAt = &now
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.changes.MarkDirty(FieldArchivedAt)
	p.events = append(p.events, &ProductArchivedEvent{
		ProductID:   p.id,
		OccurredAt_: now,
	})
	return nil
}
