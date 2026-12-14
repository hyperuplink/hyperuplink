package markup

import (
	"bytes"
	"strings"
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
			if !onBoard(link.Destination) {
				link.SetAttributeString("rel", []byte(ExternalRel))
			}
		case *ast.AutoLink:
			if !onBoard(link.URL(reader.Source())) {
				link.SetAttributeString("rel", []byte(ExternalRel))
			}
		}
		return ast.WalkContinue, nil
	})
}

func onBoard(destination []byte) bool {
	href := string(util.URLEscape(destination, true))
	switch {
	case strings.HasPrefix(href, "#"), strings.HasPrefix(href, "?"):
		return true
	case strings.HasPrefix(href, "/"):
		return len(href) == 1 || (href[1] != '/' && href[1] != '\\')
	}
	return false
}
