package render

import (
	"strings"
	"testing"
)

func TestPageCards(t *testing.T) {
	out, err := Markdown([]byte("# First\n\ntext\n\n---\n\n## Second\n\nmore\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	if count := strings.Count(got, `<div class="page">`); count != 2 {
		t.Fatalf("got %d page cards, want 2: %s", count, got)
	}
	if strings.Contains(got, "<hr") {
		t.Errorf("separator should not be rendered as a rule: %s", got)
	}
	if !strings.Contains(got, "<h1") || !strings.Contains(got, "<h2") {
		t.Errorf("page content missing: %s", got)
	}
	if strings.Count(got, "</div>") != 2 {
		t.Errorf("page cards are not closed: %s", got)
	}
}

func TestPageCardsPreserveMarkdown(t *testing.T) {
	out, err := Markdown([]byte("---\naliases: Demo\nline-chars: 30\n---\n> [!NOTE] Title\n> Contents\n\n| A | B |\n|---|---|\n| 1 | 2 |\n\n---\n\nSecond page\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{
		`<div class="page">`,
		`callout-note`,
		"<table>",
		"<p>Second page</p>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q: %s", want, got)
		}
	}
	if strings.Contains(got, "aliases") {
		t.Errorf("frontmatter leaked into body: %s", got)
	}
}

func TestPageCardsWithoutSeparator(t *testing.T) {
	source := "# Only page\n\ntext\n"
	out, err := Markdown([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "class=\"page\"") {
		t.Fatalf("document without --- should not be wrapped: %s", out)
	}
	if !strings.Contains(string(out), "<h1") {
		t.Fatalf("body missing: %s", out)
	}
}

func TestNestedSeparatorIsNotAPageBreak(t *testing.T) {
	out, err := Markdown([]byte("> ---\n\ntext\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "class=\"page\"") {
		t.Fatalf("thematic break inside quote must not split pages: %s", out)
	}
}

func TestConsecutiveSeparators(t *testing.T) {
	out, err := Markdown([]byte("a\n\n---\n\n---\n\nb\n"))
	if err != nil {
		t.Fatal(err)
	}
	// Empty sections are skipped: only "a" and "b" become cards.
	if count := strings.Count(string(out), `<div class="page">`); count != 2 {
		t.Fatalf("got %d cards, want 2: %s", count, out)
	}
}
