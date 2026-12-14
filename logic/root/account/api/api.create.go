package api

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/apikey"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type CreateInput struct {
	KeyName     string `json:"name" form:"name" validate:"required,min=1,max=64"`
	ExpiresDays int    `json:"expires_days" form:"expires_days" validate:"min=0,max=3650"`
}

func Create(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	in *CreateInput,
) (key *apikey.APIKey, secret string, err error) {
	key, secret, err = create(ctx, rt, usr, in.KeyName, apikey.Manual, in.ExpiresDays)
	if errors.Is(err, errs.ErrNoRows) {
		return nil, "", errs.ErrForbidden
	}
	return key, secret, err
}

func CreateSignIn(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	name string,
) (key *apikey.APIKey, secret string, err error) {
	key, secret, err = create(ctx, rt, usr, name, apikey.SignIn, apikey.SignInDays)
	if errors.Is(err, errs.ErrNoRows) {
		return nil, "", errs.ErrUsernamePasswordWrong
	}
	if err != nil {
		return nil, "", err
	}
	if _, err = gh.Repositories(rt).APIKey.PruneSignInKeys(ctx, usr.ID, apikey.SignInKeep); err != nil {
		return nil, "", err
	}
	return key, secret, nil
}

func create(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	name string,
	kind apikey.Kind,
	days int,
) (key *apikey.APIKey, secret string, err error) {
	expires := pgtype.Timestamp{}
	if days > 0 {
		expires = pgtype.Timestamp{Time: time.Now().UTC().AddDate(0, 0, days), Valid: true}
	}

	if key, secret, err = apikey.New(usr.ID, name, kind, expires); err != nil {
		return nil, "", err
	}

	if key.ID, err = gh.Repositories(rt).APIKey.Create(ctx, key, usr.CredentialsChangedAt); err != nil {
		return nil, "", err
	}

	return key, secret, nil
}
