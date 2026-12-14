package markup

import (
	"bytes"
	"regexp"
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

const (
	ExternalRel    = "nofollow ugc noopener"
	AttachmentPath = "/attachment/"
)

var attachmentImage = regexp.MustCompile(`^` + regexp.QuoteMeta(AttachmentPath) +
	`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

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
	var images []*ast.Image
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if img, ok := n.(*ast.Image); ok && entering && !attachmentImage.Match(util.URLEscape(img.Destination, true)) {
			images = append(images, img)
		}
		return ast.WalkContinue, nil
	})
	for _, img := range images {
		parent := img.Parent()
		dataURL := bytes.HasPrefix(bytes.ToLower(bytes.TrimSpace(img.Destination)), []byte("data:"))
		if dataURL || insideLink(img) {
			if !img.HasChildren() && !dataURL {
				parent.InsertBefore(parent, img, ast.NewString(img.Destination))
			}
			for child := img.FirstChild(); child != nil; {
				next := child.NextSibling()
				parent.InsertBefore(parent, img, child)
				child = next
			}
			parent.RemoveChild(parent, img)
			continue
		}

		link := ast.NewLink()
		link.Destination = img.Destination
		link.Title = img.Title
		if !img.HasChildren() {
			link.AppendChild(link, ast.NewString(img.Destination))
		}
		for child := img.FirstChild(); child != nil; {
			next := child.NextSibling()
			link.AppendChild(link, child)
			child = next
		}
		parent.ReplaceChild(parent, img, link)
	}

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

func insideLink(n ast.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.(type) {
		case *ast.Link, *ast.AutoLink:
			return true
		}
	}
	return false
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
