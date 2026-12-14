package markup

import (
	"bytes"
	"net/url"
	"sync"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const ExternalRel = "nofollow ugc noopener"

var (
	once     sync.Once
	renderer goldmark.Markdown
)

func instance() goldmark.Markdown {
	once.Do(func() {
		renderer = goldmark.New(
			goldmark.WithExtensions(
				extension.Strikethrough,
				extension.TaskList,
				extension.NewTable(),
				highlighting.NewHighlighting(
					highlighting.WithStyle("xcode"),
					highlighting.WithFormatOptions(
						chromahtml.WithLineNumbers(true),
					),
				),
			),
			goldmark.WithParserOptions(
				parser.WithASTTransformers(util.Prioritized(relTransformer{}, 100)),
			),
		)
	})
	return renderer
}

func Convert(src string) (string, error) {
	var buf bytes.Buffer
	if err := instance().Convert([]byte(src), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

type relTransformer struct{}

func (relTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch link := n.(type) {
		case *ast.Link:
			if absolute(string(link.Destination)) {
				link.SetAttributeString("rel", []byte(ExternalRel))
			}
		case *ast.AutoLink:
			if link.AutoLinkType == ast.AutoLinkURL && absolute(string(link.URL(reader.Source()))) {
				link.SetAttributeString("rel", []byte(ExternalRel))
			}
		}
		return ast.WalkContinue, nil
	})
}

func absolute(destination string) bool {
	u, err := url.Parse(destination)
	return err == nil && u.Host != ""
}
