package domain

// ChangeTracker tracks which fields have been modified for optimized updates.
type ChangeTracker struct {
	dirtyFields map[string]bool
}

// NewChangeTracker creates a new ChangeTracker.
func NewChangeTracker() *ChangeTracker {
	return &ChangeTracker{
		dirtyFields: make(map[string]bool),
	}
}

// MarkDirty marks a field as modified.
func (ct *ChangeTracker) MarkDirty(field string) {
	if ct != nil && ct.dirtyFields != nil {
		ct.dirtyFields[field] = true
	}
}

// Dirty returns true if the field has been modified.
func (ct *ChangeTracker) Dirty(field string) bool {
	if ct == nil || ct.dirtyFields == nil {
		return false
	}
	return ct.dirtyFields[field]
}

// Clear clears all dirty flags (e.g., after persist).
func (ct *ChangeTracker) Clear() {
	if ct != nil && ct.dirtyFields != nil {
		ct.dirtyFields = make(map[string]bool)
	}
}
