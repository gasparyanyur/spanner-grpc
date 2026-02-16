package m_outbox

import (
	"encoding/json"
	"time"

	"cloud.google.com/go/spanner"
)

// Table name
const Table = "outbox_events"

// Data represents an outbox event row.
type Data struct {
	EventID     string
	EventType   string
	AggregateID string
	Payload     json.RawMessage
	Status      string
	CreatedAt   time.Time
	ProcessedAt spanner.NullTime
}

// Status values
const (
	StatusPending = "pending"
	StatusDone    = "done"
)
