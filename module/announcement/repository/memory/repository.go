package memory

import (
	"context"
	"sync"

	"siakup-be-test-starter/module/announcement/domain"
)

// Repository is a thread-safe in-memory store. No real database is used for
// this test — you don't need Postgres, Docker, or any external service.
type Repository struct {
	mu     sync.Mutex
	data   map[string]*domain.Announcement
	nextID int
}

func NewRepository() *Repository {
	return &Repository{
		data: make(map[string]*domain.Announcement),
	}
}

// FindAll must:
//   - filter by filter.TargetRole (exact match) when non-empty
//   - filter by filter.Search (case-insensitive substring match on Title) when non-empty
//   - return records sorted by CreatedAt descending (newest first)
//   - apply pagination via filter.GetLimit() / filter.GetOffset() when filter.Size > 0
//   - return the TOTAL matching count (before pagination is applied) as the second value
//
// TODO(candidate): implement this method.
func (r *Repository) FindAll(ctx context.Context, filter domain.AnnouncementFilter) ([]*domain.Announcement, int64, error) {
	panic("not implemented")
}

// Store must assign a new unique Id (use r.nextID, protected by r.mu), set
// CreatedAt/UpdatedAt to the current time, and persist the record.
//
// TODO(candidate): implement this method.
func (r *Repository) Store(ctx context.Context, announcement *domain.Announcement) error {
	panic("not implemented")
}
