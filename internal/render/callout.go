package render

import (
	"fmt"
	stdhtml "html"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Callout renders GitHub-style alerts as cards:
//
//	> [!NOTE] Title
//	> Contents
//
// Supported variants are NOTE, TIP, IMPORTANT, WARNING and CAUTION.
var Callout goldmark.Extender = calloutExtension{}

var calloutMarker = regexp.MustCompile(`^\[!([A-Za-z]+)\][ \t]*(.*)$`)

var calloutTitles = map[string]string{
	"NOTE":      "Note",
	"TIP":       "Tip",
	"IMPORTANT": "Important",
	"WARNING":   "Warning",
	"CAUTION":   "Caution",
}

// KindCallout is the node kind of a rendered callout card.
var KindCallout = ast.NewNodeKind("Callout")

type calloutNode struct {
	ast.BaseBlock
	Variant string
	Title   string
}

func (n *calloutNode) Kind() ast.NodeKind { return KindCallout }

func (n *calloutNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{
		"variant": n.Variant,
		"title":   n.Title,
	}, nil)
}

type calloutExtension struct{}

func (calloutExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithASTTransformers(
		util.Prioritized(calloutTransformer{}, 500),
	))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(calloutHTMLRenderer{}, 500),
	))
}

type calloutTransformer struct{}

func (calloutTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()

	// Collect first, then mutate: walking while replacing nodes is fragile.
	var quotes []*ast.Blockquote
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			if quote, ok := n.(*ast.Blockquote); ok {
				quotes = append(quotes, quote)
			}
		}
		return ast.WalkContinue, nil
	})

	for _, quote := range quotes {
		transformCallout(quote, source)
	}
}

// markerLine returns the plain text of the first line of a paragraph and the
// text nodes that make it up. goldmark splits "[!NOTE]" into several text
// nodes because "[" can start a link, so a single node is not enough.
func markerLine(paragraph *ast.Paragraph, source []byte) (string, []ast.Node) {
	var b strings.Builder
	var nodes []ast.Node
	for c := paragraph.FirstChild(); c != nil; c = c.NextSibling() {
		textNode, ok := c.(*ast.Text)
		if !ok {
			break
		}
		b.Write(textNode.Segment.Value(source))
		nodes = append(nodes, c)
		if textNode.SoftLineBreak() || textNode.HardLineBreak() {
			break
		}
	}
	return b.String(), nodes
}

func transformCallout(quote *ast.Blockquote, source []byte) {
	parent := quote.Parent()
	if parent == nil {
		return
	}
	paragraph, ok := quote.FirstChild().(*ast.Paragraph)
	if !ok {
		return
	}
	line, markerNodes := markerLine(paragraph, source)
	if len(markerNodes) == 0 {
		return
	}

	match := calloutMarker.FindStringSubmatch(line)
	if match == nil {
		return
	}
	variant := strings.ToUpper(match[1])
	if _, ok := calloutTitles[variant]; !ok {
		return
	}
	title := strings.TrimSpace(match[2])

	// The whole marker line is not part of the card body.
	for _, node := range markerNodes {
		paragraph.RemoveChild(paragraph, node)
	}
	if !paragraph.HasChildren() {
		quote.RemoveChild(quote, paragraph)
	}

	card := &calloutNode{Variant: variant, Title: title}
	for child := quote.FirstChild(); child != nil; {
		next := child.NextSibling()
		quote.RemoveChild(quote, child)
		card.AppendChild(card, child)
		child = next
	}
	parent.ReplaceChild(parent, quote, card)
}

type calloutHTMLRenderer struct{}

func (calloutHTMLRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindCallout, renderCallout)
}

func renderCallout(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	card := n.(*calloutNode)
	variant := strings.ToLower(card.Variant)

	if entering {
		_, _ = fmt.Fprintf(w, "<div class=\"callout callout-%s\">\n", variant)
		title := card.Title
		if title == "" {
			title = calloutTitles[card.Variant]
		}
		_, _ = fmt.Fprintf(w, "<div class=\"callout-title\">%s</div>\n", stdhtml.EscapeString(title))
		_, _ = w.WriteString("<div class=\"callout-body\">\n")
		return ast.WalkContinue, nil
	}

	_, _ = w.WriteString("</div>\n</div>\n")
	return ast.WalkContinue, nil
}
