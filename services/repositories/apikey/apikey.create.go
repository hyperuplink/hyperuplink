package apikey

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/models/apikey"
)

func (repo *Repository) Create(ctx context.Context, model *apikey.APIKey, credentialsAt pgtype.Timestamp) (rowID uuid.UUID, err error) {
	return database.Value[uuid.UUID](ctx, repo.db, `INSERT INTO apikeys (
		 user_id
		,name
		,secret_hash
		,kind
		,expires_at
		,created_at
		,updated_at
		) SELECT
		 $1::uuid
		,$2::varchar
		,$3::varchar
		,$4::varchar
		,$5::timestamp
		,NOW()
		,NOW()
		WHERE EXISTS (
			SELECT 1 FROM users
			WHERE id = $1::uuid AND credentials_changed_at = $6::timestamp
			FOR SHARE
		) RETURNING id`,
		model.UserID,
		model.Name,
		model.SecretHash,
		model.Kind,
		model.ExpiresAt,
		credentialsAt,
	)
}
