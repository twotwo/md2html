package render

import (
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Page wraps sections of the document separated by a thematic break (`---`)
// in `<div class="page">` cards. Documents without a separator are untouched.
var Page goldmark.Extender = pageExtension{}

// KindPage is the node kind of a page card.
var KindPage = ast.NewNodeKind("Page")

type pageNode struct {
	ast.BaseBlock
}

func (n *pageNode) Kind() ast.NodeKind { return KindPage }

func (n *pageNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

type pageExtension struct{}

func (pageExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithASTTransformers(
		util.Prioritized(pageTransformer{}, 600),
	))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(pageHTMLRenderer{}, 600),
	))
}

type pageTransformer struct{}

func (pageTransformer) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	var sections [][]ast.Node
	var current []ast.Node
	separators := 0

	for child := doc.FirstChild(); child != nil; {
		next := child.NextSibling()
		if child.Kind() == ast.KindThematicBreak {
			separators++
			sections = append(sections, current)
			current = nil
			doc.RemoveChild(doc, child)
		} else {
			current = append(current, child)
		}
		child = next
	}
	sections = append(sections, current)

	if separators == 0 {
		// Keep plain documents exactly as goldmark renders them.
		return
	}

	for _, nodes := range sections {
		if len(nodes) == 0 {
			continue
		}
		page := &pageNode{}
		for _, node := range nodes {
			doc.RemoveChild(doc, node)
			page.AppendChild(page, node)
		}
		doc.AppendChild(doc, page)
	}
}

type pageHTMLRenderer struct{}

func (pageHTMLRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindPage, renderPage)
}

func renderPage(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<div class=\"page\">\n")
	} else {
		_, _ = w.WriteString("</div>\n")
	}
	return ast.WalkContinue, nil
}
