package revision

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Revision struct {
	ID            uuid.UUID        `json:"id"`
	TopicID       uuid.NullUUID    `json:"topic_id"`
	ReplyID       uuid.NullUUID    `json:"reply_id"`
	Revision      int              `json:"revision"`
	EditorID      uuid.NullUUID    `json:"editor_id"`
	Name          string           `json:"name"`
	Text          string           `json:"text"`
	AttachmentIDs []uuid.UUID      `json:"attachment_ids"`
	CreatedAt     pgtype.Timestamp `json:"created_at"`
}

type VRevision struct {
	Revision

	EditorUsername string `json:"editor_username"`
}
