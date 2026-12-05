package cli

import (
	"errors"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		want     Config
		wantErr  string
		wantHelp bool
	}{
		{
			name: "defaults",
			args: []string{"README.md"},
			want: Config{MarkdownFile: "README.md", Host: "127.0.0.1", Port: 8080, Title: "README.md"},
		},
		{
			name: "long options",
			args: []string{"--css", "a.css", "--port", "9000", "--host", "0.0.0.0", "--title", "标题", "doc/x.md"},
			want: Config{MarkdownFile: "doc/x.md", CSSFile: "a.css", Host: "0.0.0.0", Port: 9000, Title: "标题"},
		},
		{
			name: "short options",
			args: []string{"-c", "a.css", "-p", "0", "-H", "localhost", "-t", "T", "x.md"},
			want: Config{MarkdownFile: "x.md", CSSFile: "a.css", Host: "localhost", Port: 0, Title: "T"},
		},
		{
			name: "version",
			args: []string{"--version"},
			want: Config{ShowVersion: true},
		},
		{name: "help", args: []string{"-h"}, wantHelp: true},
		{name: "missing file", args: nil, wantErr: "缺少 markdown 文件"},
		{name: "too many files", args: []string{"a.md", "b.md"}, wantErr: "只能指定一个"},
		{name: "bad port", args: []string{"-p", "abc", "a.md"}, wantErr: "无效端口"},
		{name: "port out of range", args: []string{"--port", "70000", "a.md"}, wantErr: "无效端口"},
		{
			name:    "conflicting aliases",
			args:    []string{"-p", "1", "--port", "2", "a.md"},
			wantErr: "冲突",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args, "v1.2.3")
			if tt.wantHelp {
				if !errors.Is(err, ErrHelp) {
					t.Fatalf("want ErrHelp, got %v", err)
				}
				return
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("want error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestUsage(t *testing.T) {
	_, _ = Parse([]string{"--help"}, "v1")
	var b strings.Builder
	Usage(&b, "v1.2.3")
	for _, want := range []string{"md2html v1.2.3", "--css", "--port", "--host"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("usage missing %q", want)
		}
	}
}
