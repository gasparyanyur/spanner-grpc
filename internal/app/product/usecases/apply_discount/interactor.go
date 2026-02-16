package apply_discount

import (
	"context"
	"time"

	"test-task/internal/app/product/contracts"
	"test-task/internal/app/product/domain"
	"test-task/internal/app/product/events"
	"test-task/internal/pkg/clock"
	"test-task/internal/pkg/committer"
)

// Request for applying a discount.
type Request struct {
	ProductID   string
	Percent     int
	StartDate   time.Time
	EndDate     time.Time
}

// Interactor handles discount application.
type Interactor struct {
	repo      contracts.ProductRepo
	outbox    contracts.OutboxRepo
	committer committer.Committer
	clock     clock.Clock
}

// NewInteractor creates a new apply discount interactor.
func NewInteractor(repo contracts.ProductRepo, outbox contracts.OutboxRepo, c committer.Committer, cl clock.Clock) *Interactor {
	return &Interactor{
		repo:      repo,
		outbox:    outbox,
		committer: c,
		clock:     cl,
	}
}

// Execute applies a discount to a product.
func (it *Interactor) Execute(ctx context.Context, req Request) error {
	product, err := it.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	discount, err := domain.NewDiscount(req.Percent, req.StartDate, req.EndDate)
	if err != nil {
		return err
	}

	if err := product.ApplyDiscount(discount, it.clock.Now()); err != nil {
		return err
	}

	plan := committer.NewPlan()

	if mut := it.repo.UpdateMut(product); mut != nil {
		plan.Add(mut)
	}

	for _, event := range product.DomainEvents() {
		payload := events.Enrich(event)
		if mut := it.outbox.InsertMut(event.EventType(), event.AggregateID(), payload); mut != nil {
			plan.Add(mut)
		}
	}

	return it.committer.Apply(ctx, plan)
}
