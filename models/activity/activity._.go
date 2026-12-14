package activity

import (
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Kind string

const (
	TopicView           Kind = "topic_view"
	AdminVisit          Kind = "admin_visit"
	AdminSettingsUpdate Kind = "admin_settings_update"

	ModerationEdit    Kind = "moderation_edit"
	ModerationDelete  Kind = "moderation_delete"
	ModerationRestore Kind = "moderation_restore"
	ModerationSpam    Kind = "moderation_spam"
	ModerationLock    Kind = "moderation_lock"
	ModerationUnlock  Kind = "moderation_unlock"
	ModerationPin     Kind = "moderation_pin"
	ModerationUnpin   Kind = "moderation_unpin"
	ModerationMove    Kind = "moderation_move"
	ModerationDismiss Kind = "moderation_dismiss"
	ModerationApprove Kind = "moderation_approve"

	AdminBan     Kind = "admin_ban"
	AdminUnban   Kind = "admin_unban"
	AdminConfirm Kind = "admin_confirm"
	AdminDelete  Kind = "admin_delete"

	AdminTwofactorReset Kind = "admin_twofactor_reset"
)

type Subject string

const (
	Topic   Subject = "topic"
	Reply   Subject = "reply"
	Setting Subject = "setting"
	User    Subject = "user"
	Page    Subject = "page"
)

type Policy int

const (
	Buffered Policy = iota
	Immediate
)

func (k Kind) Policy() Policy {
	switch k {
	case TopicView:
		return Buffered
	default:
		return Immediate
	}
}

func ModerationKinds() []string {
	return []string{
		string(ModerationEdit),
		string(ModerationDelete),
		string(ModerationRestore),
		string(ModerationSpam),
		string(ModerationLock),
		string(ModerationUnlock),
		string(ModerationPin),
		string(ModerationUnpin),
		string(ModerationMove),
		string(ModerationDismiss),
		string(ModerationApprove),
	}
}

func AdminKinds() []string {
	return append([]string{
		string(AdminVisit),
		string(AdminSettingsUpdate),
		string(AdminBan),
		string(AdminUnban),
		string(AdminConfirm),
		string(AdminDelete),
		string(AdminTwofactorReset),
	}, ModerationKinds()...)
}

func (k Kind) Coalesces() bool {
	switch k {
	case TopicView:
		return true
	default:
		return false
	}
}

type Context struct {
	Path       string   `json:"path,omitempty"`
	Setting    string   `json:"setting,omitempty"`
	Changed    []string `json:"changed,omitempty"`
	Reason     string   `json:"reason,omitempty"`
	CategoryID string   `json:"category_id,omitempty"`
	AuthorID   string   `json:"author_id,omitempty"`
	ForumID    string   `json:"forum_id,omitempty"`
	Username   string   `json:"username,omitempty"`
	Until      string   `json:"until,omitempty"`
}

type Key struct {
	Kind      Kind
	ActorID   uuid.UUID
	DedupeKey string
}

type Record struct {
	Key

	Subject   Subject
	SubjectID uuid.NullUUID
	Context   []byte
	Count     int
}

type Activity struct {
	ID        uuid.UUID     `json:"id"`
	Kind      Kind          `json:"kind"`
	ActorID   uuid.UUID     `json:"actor_id"`
	Subject   Subject       `json:"subject"`
	SubjectID uuid.NullUUID `json:"subject_id"`
	DedupeKey pgtype.Text   `json:"dedupe_key"`
	Count     int           `json:"count"`
	Context   []byte        `json:"context"`

	CreatedAt pgtype.Timestamp `json:"created_at"`
	UpdatedAt pgtype.Timestamp `json:"updated_at"`
	DeletedAt pgtype.Timestamp `json:"deleted_at"`
}

func NewTopicView(actorID uuid.UUID, topicID uuid.UUID) Record {
	return Record{
		Key: Key{
			Kind:      TopicView,
			ActorID:   actorID,
			DedupeKey: topicID.String(),
		},
		Subject:   Topic,
		SubjectID: uuid.NullUUID{UUID: topicID, Valid: true},
		Count:     1,
	}
}

func NewAdminVisit(actorID uuid.UUID, path string) (rec Record, err error) {
	var ctx []byte
	if ctx, err = json.Marshal(Context{Path: path}); err != nil {
		return rec, err
	}

	return Record{
		Key:     Key{Kind: AdminVisit, ActorID: actorID},
		Subject: Page,
		Context: ctx,
		Count:   1,
	}, nil
}

func NewAdminSettingsUpdate(
	actorID uuid.UUID,
	settingID string,
	changed []string,
) (rec Record, err error) {
	var ctx []byte
	if ctx, err = json.Marshal(Context{
		Setting: settingID,
		Changed: changed,
	}); err != nil {
		return rec, err
	}

	return Record{
		Key:     Key{Kind: AdminSettingsUpdate, ActorID: actorID},
		Subject: Setting,
		Context: ctx,
		Count:   1,
	}, nil
}

func NewModeration(
	kind Kind,
	actorID uuid.UUID,
	subject Subject,
	subjectID uuid.UUID,
	context Context,
) (rec Record, err error) {
	var ctx []byte
	if ctx, err = json.Marshal(context); err != nil {
		return rec, err
	}

	return Record{
		Key:       Key{Kind: kind, ActorID: actorID},
		Subject:   subject,
		SubjectID: uuid.NullUUID{UUID: subjectID, Valid: true},
		Context:   ctx,
		Count:     1,
	}, nil
}

func NewAdminUserAction(
	kind Kind,
	actorID uuid.UUID,
	userID uuid.UUID,
	context Context,
) (rec Record, err error) {
	var ctx []byte
	if ctx, err = json.Marshal(context); err != nil {
		return rec, err
	}

	return Record{
		Key:       Key{Kind: kind, ActorID: actorID},
		Subject:   User,
		SubjectID: uuid.NullUUID{UUID: userID, Valid: true},
		Context:   ctx,
		Count:     1,
	}, nil
}
