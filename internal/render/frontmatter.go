package render

import (
	"bytes"
	"strconv"
	"strings"
)

// DefaultLineChars is used when the frontmatter does not provide a valid
// line-chars value.
const DefaultLineChars = 80

// Frontmatter is the YAML-style header of a markdown file plus the body that
// remains after the header is removed.
type Frontmatter struct {
	Values map[string]string
	Body   []byte
}

// ParseFrontmatter splits a leading `---` block from the markdown source.
// Values are simple `key: value` pairs; quoted values lose their quotes.
// An unterminated or absent header leaves the source untouched.
func ParseFrontmatter(source []byte) Frontmatter {
	result := Frontmatter{
		Values: make(map[string]string),
		Body:   source,
	}

	lines := bytes.Split(source, []byte("\n"))
	if len(lines) < 3 || !isFrontmatterDelimiter(lines[0]) {
		return result
	}

	end := -1
	for i := 1; i < len(lines); i++ {
		if isFrontmatterDelimiter(lines[i]) {
			end = i
			break
		}
	}
	if end < 0 {
		return result
	}

	for _, line := range lines[1:end] {
		key, value, ok := parseFrontmatterLine(string(line))
		if ok {
			result.Values[key] = value
		}
	}
	result.Body = bytes.Join(lines[end+1:], []byte("\n"))
	return result
}

func isFrontmatterDelimiter(line []byte) bool {
	trimmed := bytes.TrimSpace(line)
	return bytes.Equal(trimmed, []byte("---")) || bytes.Equal(trimmed, []byte("..."))
}

func parseFrontmatterLine(line string) (key, value string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	sep := strings.IndexByte(line, ':')
	if sep <= 0 {
		return "", "", false
	}
	key = strings.TrimSpace(line[:sep])
	value = strings.TrimSpace(line[sep+1:])
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
		value = value[1 : len(value)-1]
	}
	return key, value, true
}

// LineChars returns the frontmatter line-chars value, clamped to a sensible
// range. Invalid values fall back to DefaultLineChars.
func (f Frontmatter) LineChars() int {
	n, err := strconv.Atoi(f.Values["line-chars"])
	if err != nil || n < 10 || n > 200 {
		return DefaultLineChars
	}
	return n
}
