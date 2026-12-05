// Package cli parses and validates command line options for md2html.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

// ErrHelp is returned when the user asked for the help screen.
var ErrHelp = errors.New("help requested")

const defaultPort = 8080

// Config contains all options needed to start the preview server.
type Config struct {
	MarkdownFile string
	CSSFile      string
	Host         string
	Port         int
	Title        string
	ShowVersion  bool
}

// Parse converts command line arguments into a Config.
func Parse(args []string, version string) (Config, error) {
	fs := flag.NewFlagSet("md2html", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var cssShort, cssLong string
	var hostShort, hostLong string
	var portShort, portLong string
	var titleShort, titleLong string
	var showVersion, helpShort, helpLong bool

	fs.StringVar(&cssShort, "c", "", "CSS 文件路径（可选）")
	fs.StringVar(&cssLong, "css", "", "CSS 文件路径（可选）")
	fs.StringVar(&hostShort, "H", "", "监听地址")
	fs.StringVar(&hostLong, "host", "", "监听地址")
	fs.StringVar(&portShort, "p", "", "监听端口（默认 "+strconv.Itoa(defaultPort)+"，0 表示随机端口）")
	fs.StringVar(&portLong, "port", "", "监听端口（默认 "+strconv.Itoa(defaultPort)+"，0 表示随机端口）")
	fs.StringVar(&titleShort, "t", "", "页面标题（默认使用文件名）")
	fs.StringVar(&titleLong, "title", "", "页面标题（默认使用文件名）")
	fs.BoolVar(&showVersion, "version", false, "显示版本号")
	fs.BoolVar(&helpShort, "h", false, "显示帮助")
	fs.BoolVar(&helpLong, "help", false, "显示帮助")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return Config{}, ErrHelp
		}
		return Config{}, err
	}
	if helpShort || helpLong {
		return Config{}, ErrHelp
	}

	// Only flags explicitly present on the command line participate in alias
	// merging; defaults of the two aliases must not be treated as a conflict.
	explicit := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { explicit[f.Name] = true })

	css, err := mergeOption("-c", cssShort, explicit["c"], "--css", cssLong, explicit["css"])
	if err != nil {
		return Config{}, err
	}
	host := "127.0.0.1"
	if explicit["H"] || explicit["host"] {
		host, err = mergeOption("-H", hostShort, explicit["H"], "--host", hostLong, explicit["host"])
		if err != nil {
			return Config{}, err
		}
	}
	portValue, err := mergeOption("-p", portShort, explicit["p"], "--port", portLong, explicit["port"])
	if err != nil {
		return Config{}, err
	}
	title, err := mergeOption("-t", titleShort, explicit["t"], "--title", titleLong, explicit["title"])
	if err != nil {
		return Config{}, err
	}

	port := defaultPort
	if portValue != "" {
		port, err = strconv.Atoi(portValue)
		if err != nil {
			return Config{}, fmt.Errorf("无效端口 %q：必须是整数", portValue)
		}
		if port < 0 || port > 65535 {
			return Config{}, fmt.Errorf("无效端口 %d：范围是 0-65535", port)
		}
	}

	rest := fs.Args()
	if showVersion {
		return Config{ShowVersion: true}, nil
	}
	if len(rest) == 0 {
		return Config{}, errors.New("缺少 markdown 文件参数")
	}
	if len(rest) > 1 {
		return Config{}, fmt.Errorf("只能指定一个 markdown 文件，实际收到 %d 个", len(rest))
	}
	if strings.TrimSpace(host) == "" {
		return Config{}, errors.New("监听地址不能为空")
	}

	markdownFile := rest[0]
	if title == "" {
		title = filepath.Base(filepath.Clean(markdownFile))
	}

	return Config{
		MarkdownFile: markdownFile,
		CSSFile:      css,
		Host:         host,
		Port:         port,
		Title:        title,
	}, nil
}

// mergeOption allows both a short and a long form for the same option.
func mergeOption(shortName, shortValue string, shortSet bool, longName, longValue string, longSet bool) (string, error) {
	if shortSet && longSet && shortValue != longValue {
		return "", fmt.Errorf("%s 与 %s 的值冲突：%q != %q", shortName, longName, shortValue, longValue)
	}
	if shortSet {
		return shortValue, nil
	}
	return longValue, nil
}

// Usage prints the command line help.
func Usage(w io.Writer, version string) {
	fmt.Fprintf(w, "md2html %s - 用浏览器预览 Markdown 渲染结果\n\n", version)
	fmt.Fprintf(w, "用法：\n  md2html [选项] <markdown 文件>\n\n")
	fmt.Fprintf(w, "选项：\n")
	fmt.Fprintf(w, "  -c, --css <路径>      自定义 CSS 文件（可选）\n")
	fmt.Fprintf(w, "  -p, --port <端口>     监听端口，默认 %d；0 表示随机端口\n", defaultPort)
	fmt.Fprintf(w, "  -H, --host <地址>     监听地址，默认 127.0.0.1\n")
	fmt.Fprintf(w, "  -t, --title <标题>    页面标题，默认使用文件名\n")
	fmt.Fprintf(w, "      --version         显示版本号\n")
	fmt.Fprintf(w, "  -h, --help            显示帮助\n\n")
	fmt.Fprintf(w, "示例：\n")
	fmt.Fprintf(w, "  md2html README.md\n")
	fmt.Fprintf(w, "  md2html --css theme.css --port 9000 doc/article.md\n")
	fmt.Fprintf(w, "  md2html -H 0.0.0.0 -p 8080 README.md\n")
}
