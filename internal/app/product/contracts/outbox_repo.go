package contracts

import (
	"cloud.google.com/go/spanner"
)

// OutboxRepo persists domain events for transactional outbox pattern.
type OutboxRepo interface {
	InsertMut(eventType, aggregateID string, payload []byte) *spanner.Mutation
}
