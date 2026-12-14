package user

import (
	"runtime"
	"time"

	"xn--gckvb8fzb.com/glides/helpers/password"
	"xn--gckvb8fzb.com/hyperuplink/errs"
)

type PasswordParams = password.Params

const hashWait = time.Second

var hashSlots = make(chan struct{}, runtime.GOMAXPROCS(0))

func withHashSlot(fn func()) error {
	timer := time.NewTimer(hashWait)
	defer timer.Stop()

	select {
	case hashSlots <- struct{}{}:
	case <-timer.C:
		return errs.ErrRateLimited
	}
	defer func() { <-hashSlots }()

	fn()
	return nil
}

func CheckHash(hash string, pw string) (match bool, params *PasswordParams, err error) {
	if serr := withHashSlot(func() {
		match, params, err = password.Check(hash, pw)
	}); serr != nil {
		return false, nil, serr
	}

	return match, params, err
}

func (m *User) generateRandomBytes(n uint32) ([]byte, error) {
	return password.RandomBytes(n)
}

func (m *User) SetRandomPassword() (err error) {
	m.Password, err = password.HashRandom()
	return err
}

func (m *User) SetPassword(pw string) (err error) {
	if serr := withHashSlot(func() {
		m.Password, err = password.Hash(pw)
	}); serr != nil {
		return serr
	}

	return err
}

func NeedsRehash(p *PasswordParams) bool {
	return p != nil && (p.Memory != password.HashMem ||
		p.Iterations != password.HashIter ||
		p.Parallelism != password.HashParallelism ||
		p.SaltLength != password.HashSaltln ||
		p.KeyLength != password.HashKeyln)
}

func (m *User) CheckPassword(pw string) (
	match bool,
	params *PasswordParams,
	err error,
) {
	return CheckHash(m.Password, pw)
}

func (m *User) SetPasswordResetSentAt(t time.Time) {
	m.PasswordResetSentAt.Time = t
	m.PasswordResetSentAt.Valid = !t.IsZero()
}
