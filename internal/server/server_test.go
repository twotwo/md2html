package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServer(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "post.md")
	css := filepath.Join(dir, "theme.css")
	write(t, md, "# 初版\n\n![dot](dot.png)\n")
	write(t, css, "body { color: red; }")
	write(t, filepath.Join(dir, "dot.png"), "fake-png")

	srv, err := New(md, css, "测试")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	check := func(path, contentType string, want ...string) {
		t.Helper()
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: status %d, body %s", path, resp.StatusCode, body)
		}
		if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, contentType) {
			t.Errorf("GET %s: Content-Type = %q, want prefix %q", path, ct, contentType)
		}
		for _, w := range want {
			if !strings.Contains(string(body), w) {
				t.Errorf("GET %s: body missing %q", path, w)
			}
		}
	}

	check("/", "text/html", "<title>测试</title>", `<h1 id="初版">初版</h1>`, `src="dot.png"`, `/style.css`)
	check("/style.css", "text/css", "color: red")
	check("/dot.png", "", "fake-png")
	check("/healthz", "text/plain", "ok")

	resp, err := http.Get(ts.URL + "/not-here")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("missing file: got %d, want 404", resp.StatusCode)
	}

	// Editing the file must be visible without restarting the server.
	write(t, md, "# 改过了\n")
	check("/", "text/html", `<h1 id="改过了">改过了</h1>`)
}

func TestServerWithoutCustomCSS(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "a.md")
	write(t, md, "hello")

	srv, err := New(md, "", "")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/style.css")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "markdown-body") {
		t.Fatalf("default css not served: status %d, body %s", resp.StatusCode, body)
	}
}

func TestNewRejectsBadPaths(t *testing.T) {
	if _, err := New("", "", ""); err == nil {
		t.Error("empty markdown path should fail")
	}
	if _, err := New("/does/not/exist.md", "", ""); err == nil {
		t.Error("missing markdown file should fail")
	}
	dir := t.TempDir()
	if _, err := New(dir, "", ""); err == nil {
		t.Error("directory as markdown should fail")
	}
	md := filepath.Join(dir, "a.md")
	write(t, md, "x")
	if _, err := New(md, filepath.Join(dir, "missing.css"), ""); err == nil {
		t.Error("missing CSS file should fail")
	}
}

func TestFrontmatterAndPageCards(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "with-fm.md")
	write(t, md, "---\naliases: Markdown Demo\nline-chars: 20\nnote: a & b\n---\n# One\n\n---\n\n## Two\n")

	srv, err := New(md, "", "T")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	page, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)

	for _, want := range []string{
		`<meta name="md2html:aliases" content="Markdown Demo">`,
		`<meta name="md2html:line-chars" content="20">`,
		`content="a &amp; b"`,
		`style="--line-chars: 20;"`,
		`data-line-chars="20"`,
		`data-fm-aliases="Markdown Demo"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page missing %q: %s", want, html)
		}
	}
	if strings.Contains(html, "aliases: Markdown Demo") {
		t.Errorf("frontmatter leaked into rendered body: %s", html)
	}
	if count := strings.Count(html, `<div class="page">`); count != 2 {
		t.Errorf("got %d page cards, want 2: %s", count, html)
	}

	cssResp, err := http.Get(ts.URL + "/style.css")
	if err != nil {
		t.Fatal(err)
	}
	defer cssResp.Body.Close()
	css, err := io.ReadAll(cssResp.Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--line-chars", `.markdown-body .page`} {
		if !strings.Contains(string(css), want) {
			t.Errorf("default css missing %q", want)
		}
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
