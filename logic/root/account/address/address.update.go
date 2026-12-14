package address

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logiccredentials "xn--gckvb8fzb.com/hyperuplink/logic/helpers/credentials"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/confirmation/emailchange"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/emailchangerequested"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

const ResendInterval = 5 * time.Minute

type UpdateInput struct {
	Address         string `json:"address" form:"address" validate:"required,max=254"`
	AddressIsJID    bool   `json:"address_is_jid" form:"address_is_jid"`
	CurrentPassword string `json:"current_password" form:"current_password" validate:"required,max=64"`
	OTPCode         string `json:"otp_code" form:"otp_code" validate:"omitempty,numeric,len=6"`
}

func Update(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	in *UpdateInput,
	subject string,
	noticeSubject string,
	confirmPath string,
) error {
	if err := logiccredentials.CheckPassword(ctx, rt, usr, in.CurrentPassword); err != nil {
		return err
	}

	if usr.OTPEnabled {
		if err := logicotp.Verify(ctx, rt, usr, in.OTPCode); err != nil {
			return err
		}
	}

	address, isJID, err := logicsession.ResolveAddress(ctx, rt, in.Address, in.AddressIsJID)
	if err != nil {
		return err
	}
	if strings.EqualFold(address, usr.Email) {
		return fmt.Errorf("%w_address_same", errs.ErrValidation)
	}

	inUse, err := gh.Repositories(rt).User.AddressInUse(ctx, address, usr.ID)
	if err != nil || inUse {
		return err
	}

	now := time.Now().UTC()
	token, err := usr.NewEmailConfirmationToken(now)
	if err != nil {
		return err
	}

	issued, err := gh.Repositories(rt).User.IssueAddressChange(ctx,
		usr.ID,
		address,
		isJID,
		usr.EmailConfirmationToken,
		now,
		now.Add(-ResendInterval),
	)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil
	}
	if err != nil {
		return err
	}
	if !issued {
		return errs.ErrRateLimited
	}

	usr.EmailUnconfirmed = address
	usr.EmailUnconfirmedIsJID = isJID

	payload, err := emailchange.New(usr, subject, token, confirmPath+"?token="+url.QueryEscape(token))
	if err != nil {
		return err
	}
	if err = gh.Dispatch(rt).EmailChange(payload); err != nil {
		return err
	}

	notice, err := emailchangerequested.New(usr, address, noticeSubject)
	if err == nil {
		err = gh.Dispatch(rt).EmailChangeRequested(notice)
	}
	if err != nil {
		rt.Error("address", "change notice failed", "error", err)
	}
	return nil
}
