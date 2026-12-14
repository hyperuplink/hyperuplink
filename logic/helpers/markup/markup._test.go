package markup

import (
	"strings"
	"testing"
)

func TestLinksLeavingTheBoardGetRel(t *testing.T) {
	for _, src := range []string{
		"[a](https://spam.example/)",
		"[a](http:spam.example)",
		"[a](&#104;ttps://spam.example/)",
		"[a](https&colon;//spam.example/)",
		"[a](https\\://spam.example/)",
		"[a](https://spam.example/%zz)",
		"[a](<https://spam.example/a\tb>)",
		"[a](//spam.example/)",
		"<https://spam.example/>",
		"[a][r]\n\n[r]: https://spam.example/",
		"| x |\n|---|\n| [a](https://spam.example/) |",
		"[a](spam.example)",
	} {
		html, err := Convert(src)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(html, `rel="`+ExternalRel+`"`) {
			t.Errorf("%q renders without rel: %s", src, html)
		}
	}
	for _, src := range []string{"[a](/_general)", "[a](#post-1)", "[a](?page=2)", "[a](/)"} {
		html, err := Convert(src)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(html, "rel=") {
			t.Errorf("%q, a link on the board, got rel: %s", src, html)
		}
	}
}
