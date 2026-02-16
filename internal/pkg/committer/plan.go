package committer

import (
	"context"

	"cloud.google.com/go/spanner"
)

// Plan collects mutations to be applied atomically.
// Implements the Golden Mutation Pattern: usecases build plans, committer applies them.
type Plan struct {
	mutations []*spanner.Mutation
}

// NewPlan creates an empty commit plan.
func NewPlan() *Plan {
	return &Plan{
		mutations: make([]*spanner.Mutation, 0),
	}
}

// Add adds a mutation to the plan. Nil mutations are ignored.
func (p *Plan) Add(mut *spanner.Mutation) {
	if mut != nil {
		p.mutations = append(p.mutations, mut)
	}
}

// Mutations returns all mutations in the plan.
func (p *Plan) Mutations() []*spanner.Mutation {
	return p.mutations
}

// Committer applies plans within a Spanner transaction.
type Committer interface {
	Apply(ctx context.Context, plan *Plan) error
}

// SpannerCommitter applies plans using Spanner read-write transactions.
type SpannerCommitter struct {
	client *spanner.Client
}

// NewSpannerCommitter creates a committer for the given Spanner client.
func NewSpannerCommitter(client *spanner.Client) *SpannerCommitter {
	return &SpannerCommitter{client: client}
}

// Apply executes all mutations in the plan atomically.
func (c *SpannerCommitter) Apply(ctx context.Context, plan *Plan) error {
	if plan == nil || len(plan.mutations) == 0 {
		return nil
	}

	_, err := c.client.Apply(ctx, plan.mutations)
	return err
}
