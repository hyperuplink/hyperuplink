package session

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/idna"
	"golang.org/x/text/secure/precis"
	"xn--gckvb8fzb.com/hyperuplink/errs"
)

var ErrAddressTaken = errors.New("err_address_taken")

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{1,31}$`)

var reservedUsernames = []string{
	"admin",
	"administrator",
	"hyperuplink",
	"moderator",
	"root",
	"support",
	"sysop",
	"system",
}

const reservedUsernamePrefix = "deleted-"

func ValidUsername(username string) bool {
	return usernamePattern.MatchString(username)
}

func ReservedUsername(username string, boardName string) bool {
	lower := strings.ToLower(username)
	if strings.HasPrefix(lower, reservedUsernamePrefix) {
		return true
	}
	for _, reserved := range reservedUsernames {
		if lower == reserved {
			return true
		}
	}

	board := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			return r
		}
		return -1
	}, strings.ToLower(boardName))

	return board != "" && lower == board
}

func validateUsername(username string, boardName string, checkReserved bool) error {
	if !ValidUsername(username) {
		return &FieldError{
			Field: "username",
			Err:   fmt.Errorf("%w_username_format", errs.ErrValidation),
		}
	}
	if checkReserved && ReservedUsername(username, boardName) {
		return &FieldError{
			Field: "username",
			Err:   fmt.Errorf("%w_username_reserved", errs.ErrValidation),
		}
	}

	return nil
}

var jidDomain = idna.New(idna.MapForLookup(), idna.Transitional(false), idna.StrictDomainName(false))

func NormalizeJID(jid string) (string, bool) {
	if strings.ContainsAny(jid, "/ \t\r\n") || strings.Count(jid, "@") != 1 {
		return "", false
	}

	local, domain, _ := strings.Cut(jid, "@")
	if local == "" || domain == "" || strings.ContainsAny(local, "\"&':<>") {
		return "", false
	}

	local, err := precis.UsernameCaseMapped.String(local)
	if err != nil || len(local) > 1023 {
		return "", false
	}

	domain, err = jidDomain.ToUnicode(strings.TrimSuffix(domain, "."))
	if err != nil || domain == "" || len(domain) > 1023 {
		return "", false
	}

	return local + "@" + strings.ToLower(domain), true
}
