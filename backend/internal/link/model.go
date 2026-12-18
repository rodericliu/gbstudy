package link

import "time"

type Row struct {
	ID          int64
	OwnerID     int64
	Slug        string
	OriginalURL string
	ExpiresAt   *time.Time
	DeletedAt   *time.Time
	DisabledAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ResolveReason string

const (
	ReasonActive   ResolveReason = "active"
	ReasonNotFound ResolveReason = "not_found"
	ReasonDisabled ResolveReason = "disabled"
	ReasonExpired  ResolveReason = "expired"
)

func (r Row) StatusAt(now time.Time) string {
	if r.DeletedAt != nil {
		return "deleted"
	}
	if r.DisabledAt != nil {
		return "disabled"
	}
	if r.ExpiresAt != nil && !r.ExpiresAt.After(now) {
		return "expired"
	}
	return "active"
}

func (r Row) ResolveReason(now time.Time) ResolveReason {
	if r.ID == 0 || r.DeletedAt != nil {
		return ReasonNotFound
	}
	if r.DisabledAt != nil {
		return ReasonDisabled
	}
	if r.ExpiresAt != nil && !r.ExpiresAt.After(now) {
		return ReasonExpired
	}
	return ReasonActive
}

type APIItem struct {
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	OriginalURL string     `json:"original_url"`
	Status      string     `json:"status"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DisabledAt  *time.Time `json:"disabled_at,omitempty"`
}

func ToAPIItem(r Row, now time.Time) APIItem {
	return APIItem{
		ID:          r.ID,
		Slug:        r.Slug,
		OriginalURL: r.OriginalURL,
		Status:      r.StatusAt(now),
		ExpiresAt:   r.ExpiresAt,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
		DisabledAt:  r.DisabledAt,
	}
}