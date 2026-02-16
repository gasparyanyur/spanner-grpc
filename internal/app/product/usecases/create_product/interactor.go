package create_product

import (
	"context"

	"test-task/internal/app/product/contracts"
	"test-task/internal/app/product/domain"
	"test-task/internal/app/product/events"
	"test-task/internal/pkg/clock"
	"test-task/internal/pkg/committer"
)

// Request for creating a product.
type Request struct {
	Name        string
	Description string
	Category    string
	BasePriceNum int64
	BasePriceDenom int64
}

// Interactor handles product creation.
type Interactor struct {
	repo      contracts.ProductRepo
	outbox    contracts.OutboxRepo
	committer committer.Committer
	clock     clock.Clock
}

// NewInteractor creates a new create product interactor.
func NewInteractor(repo contracts.ProductRepo, outbox contracts.OutboxRepo, c committer.Committer, cl clock.Clock) *Interactor {
	return &Interactor{
		repo:      repo,
		outbox:    outbox,
		committer: c,
		clock:     cl,
	}
}

// Execute creates a product following the Golden Mutation Pattern.
func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	basePrice := domain.NewMoney(req.BasePriceNum, req.BasePriceDenom)
	product, err := domain.NewProduct(req.Name, req.Description, req.Category, basePrice, it.clock.Now())
	if err != nil {
		return "", err
	}

	plan := committer.NewPlan()

	if mut := it.repo.InsertMut(product); mut != nil {
		plan.Add(mut)
	}

	for _, event := range product.DomainEvents() {
		payload := events.Enrich(event)
		if mut := it.outbox.InsertMut(event.EventType(), event.AggregateID(), payload); mut != nil {
			plan.Add(mut)
		}
	}

	if err := it.committer.Apply(ctx, plan); err != nil {
		return "", err
	}

	return product.ID(), nil
}
