package render

import (
	"strings"
	"testing"
)

func TestCallout(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
		ban  []string
	}{
		{
			name: "note with title and body",
			in:   "> [!NOTE] Title\n> Contents\n",
			want: []string{
				`<div class="callout callout-note">`,
				`<div class="callout-title">Title</div>`,
				`<div class="callout-body">`,
				"<p>Contents</p>",
			},
			ban: []string{"<blockquote>", "[!NOTE]"},
		},
		{
			name: "default title from variant",
			in:   "> [!TIP]\n> Body\n",
			want: []string{`callout-tip`, `<div class="callout-title">Tip</div>`, "<p>Body</p>"},
		},
		{
			name: "variant is case insensitive",
			in:   "> [!warning] Watch out\n> text\n",
			want: []string{`callout-warning`, `<div class="callout-title">Watch out</div>`},
		},
		{
			name: "all supported variants",
			in:   "> [!IMPORTANT] I\n\n> [!CAUTION] C\n",
			want: []string{`callout-important`, `callout-caution`},
		},
		{
			name: "body keeps markdown and multiple lines",
			in:   "> [!NOTE] Title\n> first line\n> second line\n>\n> - item\n",
			want: []string{"first line\nsecond line", "<li>item</li>"},
		},
		{
			name: "title escapes ampersand",
			in:   "> [!NOTE] A & B\n> body\n",
			want: []string{`<div class="callout-title">A &amp; B</div>`},
		},
		{
			name: "unknown variant stays a quote",
			in:   "> [!SPOILER] x\n> y\n",
			want: []string{"<blockquote>"},
			ban:  []string{"callout"},
		},
		{
			name: "ordinary quote stays a quote",
			in:   "> just a quote\n",
			want: []string{"<blockquote>", "<p>just a quote</p>"},
			ban:  []string{"callout"},
		},
		{
			name: "callout inside a list",
			in:   "- item\n\n  > [!NOTE] Nested\n  > Body\n",
			want: []string{`callout-note`, `<div class="callout-title">Nested</div>`},
		},
		{
			name: "marker must start the quote",
			in:   "> text [!NOTE] Title\n> body\n",
			want: []string{"<blockquote>"},
			ban:  []string{"callout"},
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

func TestCalloutCardIsClosed(t *testing.T) {
	out, err := Markdown([]byte("> [!NOTE] Title\n> Body\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(out), "<div") != strings.Count(string(out), "</div>") {
		t.Fatalf("unbalanced div tags in %q", out)
	}
}
