package user

import (
	"errors"
	"testing"

	"xn--gckvb8fzb.com/hyperuplink/errs"
)

func TestPasswordChecksWaitForAFreeSlot(t *testing.T) {
	for range cap(hashSlots) {
		hashSlots <- struct{}{}
	}
	defer func() {
		for range cap(hashSlots) {
			<-hashSlots
		}
	}()

	if _, _, err := CheckHash("$argon2id$v=19$m=65536,t=3,p=4$c2FsdA$a2V5", "password"); !errors.Is(err, errs.ErrRateLimited) {
		t.Errorf("a check with every slot taken = %v, want %v", err, errs.ErrRateLimited)
	}
}
