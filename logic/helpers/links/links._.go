package links

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	repoSetting "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

const replyPurpose = "reply-notifications"

var encoding = base64.RawURLEncoding

const MinKeyLength = 32

var ErrKeyTooShort = errors.New("LinkKey has to be at least 32 bytes long")

func CheckKey(linkKey string) error {
	if linkKey != "" && len(linkKey) < MinKeyLength {
		return ErrKeyTooShort
	}
	return nil
}

func key(ctx context.Context, rt *runtime.Runtime) ([]byte, error) {
	if webcfg, err := gh.WebConfigFrom(rt.Config()); err == nil && webcfg.LinkKey != "" {
		if err = CheckKey(webcfg.LinkKey); err != nil {
			return nil, err
		}
		return []byte(webcfg.LinkKey), nil
	}
	stored, err := repoSetting.GetByID[setting.LinkKey](ctx, gh.Repositories(rt).Setting, "link_key")
	if err != nil {
		return nil, err
	}
	return hex.DecodeString(stored.JSONValue.Key)
}

func mac(k []byte, userID uuid.UUID, topicID uuid.UUID) []byte {
	h := hmac.New(sha256.New, k)
	h.Write([]byte(replyPurpose))
	h.Write(userID[:])
	h.Write(topicID[:])
	return h.Sum(nil)[:16]
}

func ReplyToken(ctx context.Context, rt *runtime.Runtime, userID uuid.UUID, topicID uuid.UUID) (string, error) {
	k, err := key(ctx, rt)
	if err != nil {
		return "", err
	}
	return encoding.EncodeToString(userID[:]) + "." + encoding.EncodeToString(topicID[:]) + "." +
		encoding.EncodeToString(mac(k, userID, topicID)), nil
}

func ParseReplyToken(ctx context.Context, rt *runtime.Runtime, token string) (userID uuid.UUID, topicID uuid.UUID, err error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return uuid.Nil, uuid.Nil, errs.ErrUnsubscribeTokenWrong
	}
	u, uerr := encoding.DecodeString(parts[0])
	t, terr := encoding.DecodeString(parts[1])
	sig, serr := encoding.DecodeString(parts[2])
	if uerr != nil || terr != nil || serr != nil || len(u) != 16 || len(t) != 16 {
		return uuid.Nil, uuid.Nil, errs.ErrUnsubscribeTokenWrong
	}
	copy(userID[:], u)
	copy(topicID[:], t)

	k, err := key(ctx, rt)
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	if !hmac.Equal(sig, mac(k, userID, topicID)) {
		return uuid.Nil, uuid.Nil, errs.ErrUnsubscribeTokenWrong
	}
	return userID, topicID, nil
}
