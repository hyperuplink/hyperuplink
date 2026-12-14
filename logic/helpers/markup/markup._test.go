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

func TestImagesRenderOnlyFromAttachments(t *testing.T) {
	const id = "0b7d6c1e-8f4a-4c2b-9d3e-5a6b7c8d9e0f"
	for src, want := range map[string]string{
		"![cat](" + AttachmentPath + id + ")":                                 `<img src="` + AttachmentPath + id + `" alt="cat">`,
		"![cat](https://tracker.example/c.png)":                               `<a href="https://tracker.example/c.png" rel="` + ExternalRel + `">cat</a>`,
		"![](https://tracker.example/c.png)":                                  `<a href="https://tracker.example/c.png" rel="` + ExternalRel + `">https://tracker.example/c.png</a>`,
		"![out](/session/signout)":                                            `<a href="/session/signout">out</a>`,
		"![x](" + AttachmentPath + "nope)":                                    `<a href="` + AttachmentPath + `nope">x</a>`,
		"![x](data:image/png;base64,AAAA)":                                    `<p>x</p>`,
		"![](data:image/png;base64,AAAA)":                                     `<p></p>`,
		"[![cat](" + AttachmentPath + id + ")](https://example.org)":          `<a href="https://example.org" rel="` + ExternalRel + `"><img src="` + AttachmentPath + id + `" alt="cat"></a>`,
		"[![a](https://x.example/i.png)](https://y.example/)":                 `<a href="https://y.example/" rel="` + ExternalRel + `">a</a>`,
		"[![](https://x.example/i.png)](https://y.example/)":                  `<a href="https://y.example/" rel="` + ExternalRel + `">https://x.example/i.png</a>`,
		"![outer ![inner](https://x.example/i.png)](https://y.example/o.png)": `<a href="https://y.example/o.png" rel="` + ExternalRel + `">outer inner</a>`,
	} {
		html, err := Convert(src)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(html, want) {
			t.Errorf("%q = %s, want %s", src, html, want)
		}
		if strings.Contains(html, "<img") && !strings.Contains(want, "<img") {
			t.Errorf("%q still renders an image: %s", src, html)
		}
		if strings.Count(html, "<a ") > 1 {
			t.Errorf("%q renders a link inside a link: %s", src, html)
		}
	}
}
