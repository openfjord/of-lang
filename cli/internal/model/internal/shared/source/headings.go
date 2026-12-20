// SPDX-License-Identifier: Apache-2.0

package source

import (
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	atxHeading    = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?(?:[ \t]+#+)?[ \t]*$`)
	setextLine    = regexp.MustCompile(`^ {0,3}(=+|-+)[ \t]*$`)
	fenceLine     = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	notAParagraph = regexp.MustCompile(`^ {0,3}([-+*>|]|\d+[.)]|#|<!--)|^\s*$|^( {4}|\t)`)
	inlineLink    = regexp.MustCompile(`!?\[([^\]]*)\](?:\([^)]*\)|\[[^\]]*\])`)
	titleCase     = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*( [A-Z][A-Za-z0-9]*)*$`)
	htmlTag       = regexp.MustCompile(`</?[A-Za-z][^>]*>|<!--.*?-->`)
)

// Heading is a heading of a Markdown doc.
type Heading struct {
	// Line is the line of the heading in the file, counted from 1.
	Line int
	// Text is the text of the heading that a reader sees.
	Text string
	// ID is the id that GitHub makes for the heading (DC7).
	ID string
	// Level is the number of # marks: 1 to 6, or 1 and 2 for a heading
	// underlined with = or -.
	Level int
	// Name is the name that a ## heading in Title Case gives its section:
	// its words with no spaces (DC9). It is empty for any other heading.
	Name string
}

// HasFrontMatter reports whether a doc starts with a line of ---.
func HasFrontMatter(text string) bool {
	first, _, _ := strings.Cut(text, "\n")
	return strings.TrimRight(first, " \t\r") == "---"
}

// HeadingIDs lists the ids of the headings of a Markdown doc, in order, as
// GitHub makes them (DC7).
func HeadingIDs(text string) []string {
	var ids []string
	for _, h := range Headings(text) {
		ids = append(ids, h.ID)
	}
	return ids
}

// Headings lists the headings of a Markdown doc, in order. Front matter and
// fenced code hold no heading.
func Headings(text string) []Heading {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if HasFrontMatter(text) {
		for i := 1; i < len(lines); i++ {
			if strings.TrimRight(lines[i], " \t") == "---" {
				for j := 0; j <= i; j++ {
					lines[j] = ""
				}
				break
			}
		}
	}
	var out []Heading
	seen := map[string]int{}
	add := func(line, level int, text string) {
		h := Heading{Line: line, Level: level, Text: headingText(text), ID: uniqueID(seen, headingID(text))}
		if level == 2 && titleCase.MatchString(h.Text) {
			h.Name = strings.ReplaceAll(h.Text, " ", "")
		}
		out = append(out, h)
	}
	fence := ""
	prev := ""
	paragraph := false
	for i, line := range lines {
		if fence != "" {
			if m := fenceLine.FindStringSubmatch(line); m != nil && m[1][0] == fence[0] && len(m[1]) >= len(fence) && strings.Trim(strings.TrimSpace(line), m[1][:1]) == "" {
				fence = ""
			}
			continue
		}
		if m := fenceLine.FindStringSubmatch(line); m != nil {
			fence, paragraph = m[1], false
			continue
		}
		if m := atxHeading.FindStringSubmatch(line); m != nil {
			add(i+1, len(m[1]), m[2])
			paragraph = false
			continue
		}
		if m := setextLine.FindStringSubmatch(line); paragraph && m != nil {
			level := 2
			if m[1][0] == '=' {
				level = 1
			}
			add(i, level, strings.TrimSpace(prev))
			paragraph = false
			continue
		}
		paragraph = !notAParagraph.MatchString(line)
		prev = line
	}
	return out
}

// IsFence reports whether a line opens or closes fenced code.
func IsFence(line string) bool {
	return fenceLine.MatchString(line)
}

// uniqueID gives a repeated id -1, -2 and so on, as GitHub does.
func uniqueID(seen map[string]int, id string) string {
	out := id
	for {
		if _, ok := seen[out]; !ok {
			break
		}
		seen[id]++
		out = id + "-" + strconv.Itoa(seen[id])
	}
	seen[out] = 0
	return out
}

// headingID makes the id of a heading from its Markdown text (DC7).
func headingID(heading string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(headingText(heading)) {
		switch {
		case r == ' ':
			b.WriteRune('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// headingText is the text a reader sees of a heading: code spans keep their
// text, links and images keep their text, and HTML tags, entities, escapes
// and emphasis marks go.
func headingText(heading string) string {
	var out strings.Builder
	rest := heading
	for rest != "" {
		open := strings.IndexByte(rest, '`')
		if open < 0 {
			out.WriteString(plainText(rest))
			break
		}
		ticks := len(rest[open:]) - len(strings.TrimLeft(rest[open:], "`"))
		closeAt := strings.Index(rest[open+ticks:], rest[open:open+ticks])
		if closeAt < 0 {
			out.WriteString(plainText(rest))
			break
		}
		out.WriteString(plainText(rest[:open]))
		out.WriteString(rest[open+ticks : open+ticks+closeAt])
		rest = rest[open+ticks+closeAt+ticks:]
	}
	return strings.TrimSpace(out.String())
}

// plainText strips the marks of Markdown from text with no code span.
func plainText(s string) string {
	s = inlineLink.ReplaceAllString(s, "$1")
	s = htmlTag.ReplaceAllString(s, "")
	// An escaped character stays as it is; an underscore of emphasis goes.
	runes := []rune(s)
	var b strings.Builder
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch {
		case r == '\\' && i+1 < len(runes) && (unicode.IsPunct(runes[i+1]) || unicode.IsSymbol(runes[i+1])):
			i++
			b.WriteRune(runes[i])
		case r == '*':
			// An asterisk of emphasis goes; an escaped one stays above.
		case r == '_':
			j := i
			for j < len(runes) && runes[j] == '_' {
				j++
			}
			before := i > 0 && isWordRune(runes[i-1])
			after := j < len(runes) && isWordRune(runes[j])
			if before && after {
				b.WriteString(string(runes[i:j]))
			}
			i = j - 1
		default:
			b.WriteRune(r)
		}
	}
	return html.UnescapeString(b.String())
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}
