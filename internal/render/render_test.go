package render

import (
	"strings"
	"testing"
)

func TestMarkdown(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
		ban  []string
	}{
		{
			name: "heading with anchor",
			in:   "# Hello World\n\ntext",
			want: []string{`<h1 id="hello-world">Hello World</h1>`, "<p>text</p>"},
		},
		{
			name: "gfm table",
			in:   "| A | B |\n|---|---|\n| 1 | 2 |",
			want: []string{"<table>", "<th>A</th>", "<td>1</td>"},
		},
		{
			name: "task list",
			in:   "- [x] done\n- [ ] todo",
			want: []string{`type="checkbox"`, "checked", "todo"},
		},
		{
			name: "strikethrough and autolink",
			in:   "~~old~~ https://example.com",
			want: []string{"<del>old</del>", `<a href="https://example.com">https://example.com</a>`},
		},
		{
			name: "raw html is omitted",
			in:   "<script>alert(1)</script>",
			want: []string{"<!-- raw HTML omitted -->"},
			ban:  []string{"<script>"},
		},
		{
			name: "duplicate headings get unique ids",
			in:   "# 初版\n\n## 初版\n\n# Hello World",
			want: []string{`<h1 id="初版">初版</h1>`, `<h2 id="初版-1">初版</h2>`, `<h1 id="hello-world">Hello World</h1>`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Markdown([]byte(tt.in))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			out := string(got)
			for _, want := range tt.want {
				if !strings.Contains(out, want) {
					t.Errorf("output %q missing %q", out, want)
				}
			}
			for _, bad := range tt.ban {
				if strings.Contains(out, bad) {
					t.Errorf("output %q contains forbidden %q", out, bad)
				}
			}
		})
	}
}
