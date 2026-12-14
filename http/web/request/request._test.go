package request

import (
	"errors"
	"fmt"
	"testing"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/errs"
)

func TestErrorStatusFollowsTheKindOfError(t *testing.T) {
	for _, c := range []struct {
		err  error
		want int
	}{
		{fmt.Errorf("%w: connection refused", errs.ErrUnavailable), fiber.StatusServiceUnavailable},
		{errors.New("boom"), fiber.StatusInternalServerError},
		{errs.ErrInternal, fiber.StatusInternalServerError},
		{errs.ErrUsernamePasswordWrong, 0},
		{errs.ErrRateLimited, 0},
		{fmt.Errorf("%w_username_required", errs.ErrValidation), 0},
	} {
		if got := ErrorStatus(c.err); got != c.want {
			t.Errorf("ErrorStatus(%v) = %d, want %d", c.err, got, c.want)
		}
	}
}
