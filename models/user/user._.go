package user

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type User struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Role     Role      `json:"role"`
	MemberOf []string  `json:"member_of"`

	Password            string           `json:"password"`
	PasswordResetToken  string           `json:"password_reset_token"`
	PasswordResetSentAt pgtype.Timestamp `json:"password_reset_sent_at"`

	Email                   string           `json:"email"`
	EmailUnconfirmed        string           `json:"email_unconfirmed"`
	EmailConfirmationToken  string           `json:"email_confirmation_token"`
	EmailConfirmationSentAt pgtype.Timestamp `json:"email_confirmation_sent_at"`
	EmailConfirmedAt        pgtype.Timestamp `json:"email_confirmed_at"`
	EmailIsJID              bool             `json:"email_is_jid"`
	EmailUnconfirmedIsJID   bool             `json:"email_unconfirmed_is_jid"`

	Language string `json:"language"`
	Timezone string `json:"timezone"`

	OTPEnabled  bool   `json:"otp_enabled"`
	OTPSecret   string `json:"otp_secret"`
	OTPTimestep int    `json:"otp_timestep"`
	OTPLastStep int64  `json:"otp_last_step"`

	SignInLastAt         pgtype.Timestamp `json:"sign_in_last_at"`
	SignInFailedAttempts int              `json:"sign_in_failed_attempts"`
	SignInLockedAt       pgtype.Timestamp `json:"sign_in_locked_at"`
	SignInUnlockToken    string           `json:"sign_in_unlock_token"`

	ProfilePicture string `json:"profile_picture"`
	SignatureText  string `json:"signature_text"`
	SignatureHTML  string `json:"signature_html"`

	CreatedAt   pgtype.Timestamp `json:"created_at"`
	UpdatedAt   pgtype.Timestamp `json:"updated_at"`
	ConfirmedAt pgtype.Timestamp `json:"confirmed_at"`
	BannedAt    pgtype.Timestamp `json:"banned_at"`
	DeletedAt   pgtype.Timestamp `json:"deleted_at"`
	BannedUntil pgtype.Timestamp `json:"banned_until"`
	BanReason   string           `json:"ban_reason"`

	CredentialsChangedAt pgtype.Timestamp `json:"credentials_changed_at"`
}
