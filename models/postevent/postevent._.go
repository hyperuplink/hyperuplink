package postevent

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type PostEventType string

const (
	Report   PostEventType = "report"
	PollVote PostEventType = "pollvote"
)

type PostEventTarget string

const (
	Topic PostEventTarget = "topic"
	Reply PostEventTarget = "reply"
)

type ReportType int

const (
	Spam       ReportType = 0
	Misconduct ReportType = 1
	Illegal    ReportType = 2
)

type PostEvent struct {
	ID        uuid.UUID       `json:"id"`
	Type      PostEventType   `json:"type"`
	AuthorID  uuid.UUID       `json:"author_id"`
	Target    PostEventTarget `json:"target"`
	TopicID   uuid.NullUUID   `json:"topic_id"`
	ReplyID   uuid.NullUUID   `json:"reply_id"`
	Selection int             `json:"selection"`

	CreatedAt pgtype.Timestamp `json:"created_at"`
	UpdatedAt pgtype.Timestamp `json:"updated_at"`
	DeletedAt pgtype.Timestamp `json:"deleted_at"`

	ResolvedAt pgtype.Timestamp `json:"resolved_at"`
	ResolvedBy uuid.NullUUID    `json:"resolved_by"`
	Resolution Resolution       `json:"resolution"`
}

type Resolution string

const (
	Dismissed Resolution = "dismissed"
	Spammed   Resolution = "spammed"
	Deleted   Resolution = "deleted"
	Restored  Resolution = "restored"
	Banned    Resolution = "banned"
)

func (m PostEvent) ReportTypeKey() string {
	switch ReportType(m.Selection) {
	case Spam:
		return "report_type_spam"
	case Misconduct:
		return "report_type_misconduct"
	case Illegal:
		return "report_type_illegal"
	default:
		return ""
	}
}
