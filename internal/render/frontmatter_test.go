package render

import (
	"strings"
	"testing"
)

func TestParseFrontmatter(t *testing.T) {
	source := "---\naliases: Markdown Demo\nline-chars: 20\n# comment\nquoted: 'a b'\n---\n# Title\n"
	fm := ParseFrontmatter([]byte(source))

	if got := fm.Body; string(got) != "# Title\n" {
		t.Errorf("body = %q, want %q", got, "# Title\n")
	}
	want := map[string]string{
		"aliases":    "Markdown Demo",
		"line-chars": "20",
		"quoted":     "a b",
	}
	for key, value := range want {
		if got := fm.Values[key]; got != value {
			t.Errorf("values[%q] = %q, want %q", key, got, value)
		}
	}
	if _, ok := fm.Values["# comment"]; ok {
		t.Error("comment line was parsed as a field")
	}
	if got := fm.LineChars(); got != 20 {
		t.Errorf("LineChars() = %d, want 20", got)
	}
}

func TestParseFrontmatterEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		wantBody string
		wantKey  string
	}{
		{
			name:     "no frontmatter",
			source:   "# Title\n---\ntext\n",
			wantBody: "# Title\n---\ntext\n",
		},
		{
			name:     "unterminated",
			source:   "---\nline-chars: 20\n# Title\n",
			wantBody: "---\nline-chars: 20\n# Title\n",
		},
		{
			name:     "dots delimiter and CRLF",
			source:   "---\r\ntitle: x\r\n...\r\nbody\r\n",
			wantBody: "body\r\n",
			wantKey:  "title",
		},
		{
			name:     "blank lines inside",
			source:   "---\n\ntitle: x\n\n---\nbody",
			wantBody: "body",
			wantKey:  "title",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fm := ParseFrontmatter([]byte(tt.source))
			if string(fm.Body) != tt.wantBody {
				t.Errorf("body = %q, want %q", fm.Body, tt.wantBody)
			}
			if tt.wantKey != "" && fm.Values[tt.wantKey] == "" {
				t.Errorf("missing key %q in %v", tt.wantKey, fm.Values)
			}
			if tt.wantKey == "" && len(fm.Values) != 0 {
				t.Errorf("unexpected values %v", fm.Values)
			}
		})
	}
}

func TestFrontmatterIsNotRenderedAsText(t *testing.T) {
	out, err := Markdown([]byte("---\naliases: Demo\nline-chars: 20\n---\n# Title\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "aliases") || strings.Contains(string(out), "line-chars") {
		t.Fatalf("frontmatter leaked into body: %s", out)
	}
	if !strings.Contains(string(out), "<h1") {
		t.Fatalf("body heading missing: %s", out)
	}
}

func TestLineChars(t *testing.T) {
	tests := []struct {
		value string
		want  int
	}{
		{"20", 20},
		{"80", 80},
		{"", DefaultLineChars},
		{"abc", DefaultLineChars},
		{"0", DefaultLineChars},
		{"9", DefaultLineChars},
		{"201", DefaultLineChars},
		{"20.5", DefaultLineChars},
	}
	for _, tt := range tests {
		fm := Frontmatter{Values: map[string]string{"line-chars": tt.value}}
		if got := fm.LineChars(); got != tt.want {
			t.Errorf("LineChars(%q) = %d, want %d", tt.value, got, tt.want)
		}
	}
}
