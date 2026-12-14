package topic

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Kind string

const (
	Regular Kind = "regular"
	Poll    Kind = "poll"
)

type Topic struct {
	ID      uuid.UUID `json:"id"`
	ShortID string    `json:"short_id"`
	Name    string    `json:"name"`
	Slug    string    `json:"slug"`

	ForumID  uuid.UUID `json:"forum_id"`
	AuthorID uuid.UUID `json:"author_id"`

	Kind        Kind     `json:"kind"`
	Anonymous   bool     `json:"anonymous"`
	Pinned      bool     `json:"pinned"`
	Text        string   `json:"text"`
	HTML        string   `json:"html"`
	PollOptions []string `json:"poll_options"`

	AttachmentIDs []uuid.UUID `json:"attachment_ids"`

	CreatedAt   pgtype.Timestamp `json:"created_at"`
	UpdatedAt   pgtype.Timestamp `json:"updated_at"`
	EndedAt     pgtype.Timestamp `json:"ended_at"`
	ModeratedAt pgtype.Timestamp `json:"moderated_at"`
	SpammedAt   pgtype.Timestamp `json:"spammed_at"`
	LockedAt    pgtype.Timestamp `json:"locked_at"`
	DeletedAt   pgtype.Timestamp `json:"deleted_at"`
	EditedAt    pgtype.Timestamp `json:"edited_at"`
	Revision    int              `json:"revision"`
	HeldAt      pgtype.Timestamp `json:"held_at"`
}
