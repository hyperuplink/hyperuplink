package otp

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
)

const (
	sealedPrefix = "v1:"
	keyInfo      = "hyperuplink otp secret"
	MinKeyLength = 32
)

var (
	ErrKeyTooShort     = errors.New("Users.OTPKey has to be at least 32 bytes long")
	ErrKeyMissing      = errors.New("the two-factor secrets are encrypted and Users.OTPKey is empty")
	ErrSecretUnsealed  = errors.New("the two-factor secret could not be decrypted with Users.OTPKey")
	ErrSecretMalformed = errors.New("the two-factor secret is malformed")
	ErrKeyWrong        = errors.New("Users.OTPKey decrypts none of the stored two-factor secrets, restore the key that encrypted them or empty it")
)

func CheckKey(key string) error {
	if key != "" && len(key) < MinKeyLength {
		return ErrKeyTooShort
	}
	return nil
}

func configuredKey(rt *runtime.Runtime) (string, error) {
	cfg, err := gh.UsersConfigFrom(rt.Config())
	if err != nil {
		return "", err
	}
	if err = CheckKey(cfg.OTPKey); err != nil {
		return "", err
	}
	return cfg.OTPKey, nil
}

func KeyConfigured(rt *runtime.Runtime) bool {
	key, err := configuredKey(rt)
	return err == nil && key != ""
}

func aead(key string) (cipher.AEAD, error) {
	derived, err := hkdf.Key(sha256.New, []byte(key), nil, keyInfo, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(derived)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func IsSealed(stored string) bool {
	return strings.HasPrefix(stored, sealedPrefix)
}

func Seal(rt *runtime.Runtime, id uuid.UUID, secret string) (string, error) {
	key, err := configuredKey(rt)
	if err != nil || key == "" {
		return secret, err
	}
	return seal(key, id, secret)
}

func seal(key string, id uuid.UUID, secret string) (string, error) {
	gcm, err := aead(key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(secret), id[:])
	return sealedPrefix + base64.RawStdEncoding.EncodeToString(sealed), nil
}

func Open(rt *runtime.Runtime, id uuid.UUID, stored string) (string, error) {
	if !IsSealed(stored) {
		return stored, nil
	}
	key, err := configuredKey(rt)
	if err != nil {
		return "", err
	}
	if key == "" {
		return "", ErrKeyMissing
	}
	return open(key, id, stored)
}

func open(key string, id uuid.UUID, stored string) (string, error) {
	gcm, err := aead(key)
	if err != nil {
		return "", err
	}
	raw, err := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(stored, sealedPrefix))
	if err != nil || len(raw) < gcm.NonceSize() {
		return "", ErrSecretMalformed
	}
	secret, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], id[:])
	if err != nil {
		return "", ErrSecretUnsealed
	}
	return string(secret), nil
}

func unreadable(ctx context.Context, rt *runtime.Runtime, key string) (usernames []string, total int, err error) {
	rows, err := gh.Repositories(rt).User.SealedOTPSecrets(ctx, sealedPrefix)
	if err != nil {
		return nil, 0, err
	}
	for _, row := range rows {
		if key == "" {
			usernames = append(usernames, row.Username)
			continue
		}
		if _, oerr := open(key, row.ID, row.OTPSecret); oerr != nil {
			usernames = append(usernames, row.Username)
		}
	}
	return usernames, len(rows), nil
}

func Unreadable(ctx context.Context, rt *runtime.Runtime) (usernames []string, err error) {
	key, err := configuredKey(rt)
	if err != nil {
		return nil, err
	}
	usernames, _, err = unreadable(ctx, rt, key)
	return usernames, err
}

func SealStored(ctx context.Context, rt *runtime.Runtime) (sealed int, unreadableUsernames []string, err error) {
	repo := gh.Repositories(rt).User
	key, err := configuredKey(rt)
	if err != nil {
		return 0, nil, err
	}

	unreadableUsernames, total, err := unreadable(ctx, rt, key)
	if err != nil {
		return 0, nil, err
	}
	if key != "" && total > 0 && len(unreadableUsernames) == total {
		return 0, unreadableUsernames, ErrKeyWrong
	}
	if key == "" {
		return 0, unreadableUsernames, nil
	}

	plain, err := repo.PlainOTPSecrets(ctx, sealedPrefix)
	if err != nil {
		return 0, unreadableUsernames, err
	}
	for _, row := range plain {
		value, err := seal(key, row.ID, row.OTPSecret)
		if err != nil {
			return sealed, unreadableUsernames, err
		}
		changed, err := repo.SealOTPSecret(ctx, row.ID, row.OTPSecret, value)
		if err != nil {
			return sealed, unreadableUsernames, err
		}
		if changed {
			sealed++
		}
	}
	return sealed, unreadableUsernames, nil
}
