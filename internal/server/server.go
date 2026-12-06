// Package server exposes a rendered markdown file over HTTP.
package server

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	stdhtml "html"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/twotwo/md2html/internal/render"
)

// defaultCSS is compiled into the binary so that md2html works without any
// external assets.
//
//go:embed default.css
var assets embed.FS

const pageTemplate = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
{{range .Meta}}<meta name="{{.Name}}" content="{{.Value}}">
{{end}}<link rel="stylesheet" href="/style.css">
</head>
<body>
<main class="markdown-body" style="--line-chars: {{.LineChars}};" data-line-chars="{{.LineChars}}"{{range .Attrs}} {{.}}{{end}}>
{{.Body}}
</main>
</body>
</html>
`

// frontmatterMeta is a frontmatter field exposed in the HTML head.
type frontmatterMeta struct {
	Name  string
	Value string
}

type pageData struct {
	Title     string
	Body      template.HTML
	LineChars int
	Meta      []frontmatterMeta
	Attrs     []template.HTMLAttr
}

// Server renders one markdown file and serves files next to it.
type Server struct {
	markdownPath string
	cssPath      string
	title        string
	fileServer   http.Handler
	defaultCSS   []byte
	page         *template.Template
}

// New validates the input paths and prepares a Server.
func New(markdownPath, cssPath, title string) (*Server, error) {
	if markdownPath == "" {
		return nil, errors.New("markdown 文件路径不能为空")
	}
	if err := checkFile(markdownPath, "markdown"); err != nil {
		return nil, err
	}
	if cssPath != "" {
		if err := checkFile(cssPath, "CSS"); err != nil {
			return nil, err
		}
	}

	style, err := assets.ReadFile("default.css")
	if err != nil {
		return nil, fmt.Errorf("读取内置样式失败: %w", err)
	}
	page, err := template.New("page").Parse(pageTemplate)
	if err != nil {
		return nil, fmt.Errorf("解析页面模板失败: %w", err)
	}

	return &Server{
		markdownPath: markdownPath,
		cssPath:      cssPath,
		title:        title,
		fileServer:   http.FileServer(http.Dir(filepath.Dir(markdownPath))),
		defaultCSS:   style,
		page:         page,
	}, nil
}

// frontmatterAttrName turns a frontmatter key into a safe HTML name fragment.
func frontmatterAttrName(key string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(key) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	name := strings.Trim(b.String(), "-")
	if name == "" {
		return "field"
	}
	return name
}

func checkFile(path, kind string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("%s 文件 %q 不可用: %w", kind, path, err)
	}
	if info.IsDir() {
		return fmt.Errorf("%s 路径 %q 是目录，需要文件", kind, path)
	}
	return nil
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/":
		s.serveIndex(w)
	case "/style.css":
		s.serveCSS(w)
	case "/healthz":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = fmt.Fprintln(w, "ok")
	case "/favicon.ico":
		w.WriteHeader(http.StatusNoContent)
	default:
		// Relative links and images in the markdown resolve against "/", so
		// serving the markdown file's directory here makes them work.
		s.fileServer.ServeHTTP(w, r)
	}
}

func (s *Server) serveIndex(w http.ResponseWriter) {
	// Re-read on every request so a browser refresh picks up edits.
	source, err := os.ReadFile(s.markdownPath)
	if err != nil {
		http.Error(w, "读取 markdown 文件失败: "+err.Error(), http.StatusInternalServerError)
		return
	}
	frontmatter := render.ParseFrontmatter(source)
	body, err := render.Markdown(source)
	if err != nil {
		http.Error(w, "渲染 markdown 失败: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := pageData{
		Title:     s.title,
		Body:      template.HTML(body),
		LineChars: frontmatter.LineChars(),
	}
	keys := make([]string, 0, len(frontmatter.Values))
	for key := range frontmatter.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := frontmatter.Values[key]
		name := frontmatterAttrName(key)
		data.Meta = append(data.Meta, frontmatterMeta{
			Name:  "md2html:" + name,
			Value: value,
		})
		data.Attrs = append(data.Attrs, template.HTMLAttr(
			`data-fm-`+name+`="`+stdhtml.EscapeString(value)+`"`,
		))
	}

	var buf bytes.Buffer
	if err := s.page.Execute(&buf, data); err != nil {
		http.Error(w, "生成页面失败: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) serveCSS(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")

	if s.cssPath == "" {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(s.defaultCSS)
		return
	}

	// Re-read so CSS edits are visible after a refresh.
	style, err := os.ReadFile(s.cssPath)
	if err != nil {
		http.Error(w, "读取 CSS 文件失败: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(style)
}
