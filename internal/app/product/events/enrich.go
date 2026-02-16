package events

import (
	"encoding/json"

	"test-task/internal/app/product/domain"
)

// Enrich marshals a domain event to JSON for outbox storage.
func Enrich(event domain.DomainEvent) []byte {
	data := map[string]interface{}{
		"event_type":   event.EventType(),
		"aggregate_id": event.AggregateID(),
		"occurred_at":  event.OccurredAt(),
	}
	switch e := event.(type) {
	case *domain.ProductCreatedEvent:
		data["name"] = e.Name
		data["description"] = e.Description
		data["category"] = e.Category
		if e.BasePrice != nil {
			data["base_price_num"] = e.BasePrice.Numerator()
			data["base_price_denom"] = e.BasePrice.Denominator()
		}
	case *domain.ProductUpdatedEvent:
		data["name"] = e.Name
		data["description"] = e.Description
		data["category"] = e.Category
	case *domain.DiscountAppliedEvent:
		data["percent"] = e.Percent
		data["start_date"] = e.StartDate
		data["end_date"] = e.EndDate
	}
	b, _ := json.Marshal(data)
	return b
}
