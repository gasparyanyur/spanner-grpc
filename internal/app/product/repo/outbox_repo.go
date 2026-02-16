package repo

import (
	"cloud.google.com/go/spanner"
	"github.com/google/uuid"

	m_outbox "test-task/internal/models/m_outbox"
	"test-task/internal/app/product/contracts"
)

// OutboxRepo implements contracts.OutboxRepo.
type OutboxRepo struct{}

// NewOutboxRepo creates a new OutboxRepo.
func NewOutboxRepo() *OutboxRepo {
	return &OutboxRepo{}
}

// InsertMut returns a mutation to insert an outbox event.
func (r *OutboxRepo) InsertMut(eventType, aggregateID string, payload []byte) *spanner.Mutation {
	eventID := uuid.New().String()
	// Spanner JSON column accepts string (JSON text)
	payloadStr := string(payload)
	return spanner.Insert(m_outbox.Table,
		[]string{
			m_outbox.EventID, m_outbox.EventType, m_outbox.AggregateID,
			m_outbox.Payload, m_outbox.Status, m_outbox.CreatedAt,
		},
		[]interface{}{
			eventID, eventType, aggregateID,
			payloadStr, m_outbox.StatusPending, spanner.CommitTimestamp,
		},
	)
}

// Ensure OutboxRepo implements contracts.OutboxRepo
var _ contracts.OutboxRepo = (*OutboxRepo)(nil)
