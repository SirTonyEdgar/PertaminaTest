package domain

import "context"

// AnnouncementRepository is the contract the memory repository (candidate's job)
// must satisfy. Do not change this interface.
type AnnouncementRepository interface {
	FindAll(ctx context.Context, filter AnnouncementFilter) ([]*Announcement, int64, error)
	Store(ctx context.Context, announcement *Announcement) error
}
