package markup

import (
	"regexp"
	"sync"

	"xn--gckvb8fzb.com/glides/services/markdown"
)

const (
	ExternalRel    = "nofollow ugc noopener"
	AttachmentPath = "/attachment/"
)

var attachmentImage = regexp.MustCompile(`^` + regexp.QuoteMeta(AttachmentPath) +
	`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

var (
	once     sync.Once
	renderer *markdown.Markdown
	newErr   error
)

func instance() (*markdown.Markdown, error) {
	once.Do(func() {
		renderer, newErr = markdown.New(
			markdown.WithExternalLinkRel(ExternalRel),
			markdown.WithImageFilter(attachmentImage.Match),
		)
	})
	return renderer, newErr
}

func Convert(src string) (string, error) {
	md, err := instance()
	if err != nil {
		return "", err
	}
	return md.Convert(src)
}
