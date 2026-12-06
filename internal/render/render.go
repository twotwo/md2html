// Package render converts markdown source into HTML using goldmark.
package render

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

// GFM enables tables, task lists, strikethrough, autolinks and linkify.
// Raw HTML is intentionally NOT enabled: goldmark escapes it by default.
var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM, Callout, Page),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
)

// Markdown renders markdown source to an HTML fragment. A leading frontmatter
// block is stripped so it is not rendered as document text.
func Markdown(source []byte) ([]byte, error) {
	body := ParseFrontmatter(source).Body

	// A fresh parser context per call keeps heading IDs unique per document
	// and makes rendering safe for concurrent HTTP requests.
	ctx := parser.NewContext(parser.WithIDs(newHeadingIDs()))
	var buf bytes.Buffer
	if err := markdown.Convert(body, &buf, parser.WithContext(ctx)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// headingIDs generates URL-safe heading IDs. goldmark's default generator
// drops non-ASCII characters, which makes Chinese headings collapse to
// "heading"; this one keeps letters and digits from every script.
type headingIDs struct {
	used map[string]bool
}

func newHeadingIDs() *headingIDs {
	return &headingIDs{used: make(map[string]bool)}
}

func (ids *headingIDs) Generate(value []byte, kind ast.NodeKind) []byte {
	base := slugify(string(value))
	if base == "" {
		base = "heading"
		if kind != ast.KindHeading {
			base = "id"
		}
	}
	return []byte(ids.unique(base))
}

func (ids *headingIDs) Put(value []byte) {
	ids.used[string(value)] = true
}

func (ids *headingIDs) unique(base string) string {
	candidate := base
	for i := 1; ids.used[candidate]; i++ {
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
	ids.used[candidate] = true
	return candidate
}

func slugify(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
		case unicode.IsSpace(r) || r == '-' || r == '_':
			b.WriteByte('-')
		}
	}
	return b.String()
}
