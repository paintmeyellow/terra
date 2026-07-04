package generator

import (
	"regexp"
	"strings"
)

var delimsRegex = regexp.MustCompile(`["']([^"']+)["']\s*,\s*["']([^"']+)["']`)

type meta struct {
	goDelims [2]string
}

func (m *meta) delims() (left, right string) {
	return m.goDelims[0], m.goDelims[1]
}

func parseMeta(content string) (meta, string) {
	m := meta{
		goDelims: [2]string{"{{", "}}"},
	}
	if !strings.HasPrefix(content, "---\n") {
		return m, content
	}
	_, rest, _ := strings.Cut(content, "---\n")
	metaBlock, content, found := strings.Cut(rest, "---\n")
	if !found {
		return m, content
	}

	for line := range strings.SplitSeq(metaBlock, "\n") {
		if value, found := strings.CutPrefix(strings.TrimSpace(line), "go_delims:"); found {
			if matches := delimsRegex.FindStringSubmatch(value); len(matches) > 2 {
				m.goDelims = [2]string{
					strings.TrimSpace(matches[1]),
					strings.TrimSpace(matches[2]),
				}
			}
		}
	}

	return m, content
}
