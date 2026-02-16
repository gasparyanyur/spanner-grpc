package domain

import "time"

// DomainEvent is a marker for domain events (intents).
type DomainEvent interface {
	EventType() string
	AggregateID() string
	OccurredAt() time.Time
}

// ProductCreatedEvent is published when a product is created.
type ProductCreatedEvent struct {
	ProductID   string
	Name        string
	Description string
	Category    string
	BasePrice   *Money
	OccurredAt_ time.Time
}

func (e *ProductCreatedEvent) EventType() string   { return "product.created" }
func (e *ProductCreatedEvent) AggregateID() string { return e.ProductID }
func (e *ProductCreatedEvent) OccurredAt() time.Time { return e.OccurredAt_ }

// ProductUpdatedEvent is published when product details change.
type ProductUpdatedEvent struct {
	ProductID   string
	Name        string
	Description string
	Category    string
	OccurredAt_ time.Time
}

func (e *ProductUpdatedEvent) EventType() string   { return "product.updated" }
func (e *ProductUpdatedEvent) AggregateID() string { return e.ProductID }
func (e *ProductUpdatedEvent) OccurredAt() time.Time { return e.OccurredAt_ }

// ProductActivatedEvent is published when product is activated.
type ProductActivatedEvent struct {
	ProductID   string
	OccurredAt_ time.Time
}

func (e *ProductActivatedEvent) EventType() string   { return "product.activated" }
func (e *ProductActivatedEvent) AggregateID() string { return e.ProductID }
func (e *ProductActivatedEvent) OccurredAt() time.Time { return e.OccurredAt_ }

// ProductDeactivatedEvent is published when product is deactivated.
type ProductDeactivatedEvent struct {
	ProductID   string
	OccurredAt_ time.Time
}

func (e *ProductDeactivatedEvent) EventType() string   { return "product.deactivated" }
func (e *ProductDeactivatedEvent) AggregateID() string { return e.ProductID }
func (e *ProductDeactivatedEvent) OccurredAt() time.Time { return e.OccurredAt_ }

// DiscountAppliedEvent is published when discount is added.
type DiscountAppliedEvent struct {
	ProductID   string
	Percent     int
	StartDate   time.Time
	EndDate     time.Time
	OccurredAt_ time.Time
}

func (e *DiscountAppliedEvent) EventType() string   { return "discount.applied" }
func (e *DiscountAppliedEvent) AggregateID() string { return e.ProductID }
func (e *DiscountAppliedEvent) OccurredAt() time.Time { return e.OccurredAt_ }

// DiscountRemovedEvent is published when discount is removed.
type DiscountRemovedEvent struct {
	ProductID   string
	OccurredAt_ time.Time
}

func (e *DiscountRemovedEvent) EventType() string   { return "discount.removed" }
func (e *DiscountRemovedEvent) AggregateID() string { return e.ProductID }
func (e *DiscountRemovedEvent) OccurredAt() time.Time { return e.OccurredAt_ }

// ProductArchivedEvent is published when product is archived (soft delete).
type ProductArchivedEvent struct {
	ProductID   string
	OccurredAt_ time.Time
}

func (e *ProductArchivedEvent) EventType() string   { return "product.archived" }
func (e *ProductArchivedEvent) AggregateID() string { return e.ProductID }
func (e *ProductArchivedEvent) OccurredAt() time.Time { return e.OccurredAt_ }
