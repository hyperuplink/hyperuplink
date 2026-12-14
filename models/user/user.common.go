package user

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"io"
	"sort"
	"strings"
	"sync"
)

//go:embed common-passwords.txt.gz
var commonPasswordsGz []byte

var (
	commonOnce sync.Once
	common     []string
)

func commonPasswords() []string {
	commonOnce.Do(func() {
		zr, err := gzip.NewReader(bytes.NewReader(commonPasswordsGz))
		if err != nil {
			return
		}
		raw, err := io.ReadAll(zr)
		if err != nil {
			return
		}
		common = strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	})
	return common
}

func CommonPasswordCount() int {
	return len(commonPasswords())
}

func IsCommonPassword(pw string) bool {
	list := commonPasswords()
	word := strings.ToLower(pw)
	i := sort.SearchStrings(list, word)
	return i < len(list) && list[i] == word
}

func WeakPassword(pw string, avoid ...string) bool {
	if IsCommonPassword(pw) {
		return true
	}
	compact := strings.ReplaceAll(pw, " ", "")
	for _, word := range avoid {
		if word == "" {
			continue
		}
		if strings.EqualFold(pw, word) || strings.EqualFold(compact, strings.ReplaceAll(word, " ", "")) {
			return true
		}
	}
	return false
}
