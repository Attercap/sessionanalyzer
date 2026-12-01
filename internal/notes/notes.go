// Package notes parses bulletpoint session notes and builds recaps,
// plotline views and timelines.
package notes

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Entry is one bullet point from a session.
type Entry struct {
	Text      string   // bullet text without tags or time marker
	Depth     int      // nesting level, 0 for top-level bullets
	Plotlines []string // lowercase #tags found in the bullet (inherited from parents)
	When      string   // in-game time marker from a leading [..], inherited by children
}

// Session is a group of entries under a "Session N: Title" heading.
type Session struct {
	Number  int
	Title   string
	Entries []Entry
}

var (
	headingRe = regexp.MustCompile(`(?i)^#*\s*session\s+(\d+)\s*[:\-–]?\s*(.*)$`)
	bulletRe  = regexp.MustCompile(`^(\s*)[-*+]\s+(.*)$`)
	tagRe     = regexp.MustCompile(`#([\p{L}\p{N}_-]+)`)
	whenRe    = regexp.MustCompile(`^\[([^\]]+)\]\s*`)
)

// Parse reads notes from r. Lines before the first session heading and
// non-bullet lines are ignored.
func Parse(r io.Reader) ([]Session, error) {
	var sessions []Session
	type frame struct {
		indent int
		tags   []string
		when   string
	}
	var stack []frame
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := strings.ReplaceAll(sc.Text(), "\t", "    ")
		if m := headingRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil && !bulletRe.MatchString(line) {
			n, _ := strconv.Atoi(m[1])
			sessions = append(sessions, Session{Number: n, Title: strings.TrimSpace(m[2])})
			stack = nil
			continue
		}
		m := bulletRe.FindStringSubmatch(line)
		if m == nil || len(sessions) == 0 {
			continue
		}
		indent := len(m[1])
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		text := strings.TrimSpace(m[2])
		var when string
		if w := whenRe.FindStringSubmatch(text); w != nil {
			when = strings.TrimSpace(w[1])
			text = text[len(w[0]):]
		}
		var tags []string
		for _, t := range tagRe.FindAllStringSubmatch(text, -1) {
			tags = append(tags, strings.ToLower(t[1]))
		}
		if len(stack) > 0 {
			parent := stack[len(stack)-1]
			tags = unique(append(append([]string{}, parent.tags...), tags...))
			if when == "" {
				when = parent.when
			}
		} else {
			tags = unique(tags)
		}
		stack = append(stack, frame{indent, tags, when})
		s := &sessions[len(sessions)-1]
		s.Entries = append(s.Entries, Entry{Text: text, Depth: len(stack) - 1, Plotlines: tags, When: when})
	}
	return sessions, sc.Err()
}

func unique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// Recap renders the session's notes as an indented bullet list.
func Recap(s Session) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Session %d: %s\n", s.Number, s.Title)
	for _, e := range s.Entries {
		fmt.Fprintf(&b, "%s- %s\n", strings.Repeat("  ", e.Depth), e.Text)
	}
	return b.String()
}

// FindSession returns the session with the given number.
func FindSession(sessions []Session, n int) (Session, bool) {
	for _, s := range sessions {
		if s.Number == n {
			return s, true
		}
	}
	return Session{}, false
}

// PlotlineNames returns all plotline tags with their entry counts, sorted by name.
func PlotlineNames(sessions []Session) map[string]int {
	counts := map[string]int{}
	for _, s := range sessions {
		for _, e := range s.Entries {
			for _, t := range e.Plotlines {
				counts[t]++
			}
		}
	}
	return counts
}

// Plotline renders every entry tagged with the plotline, grouped by session.
func Plotline(sessions []Session, name string) string {
	name = strings.ToLower(strings.TrimPrefix(name, "#"))
	var b strings.Builder
	fmt.Fprintf(&b, "Plotline #%s\n", name)
	for _, s := range sessions {
		var lines []string
		for _, e := range s.Entries {
			for _, t := range e.Plotlines {
				if t == name {
					lines = append(lines, "  - "+e.Text)
					break
				}
			}
		}
		if len(lines) > 0 {
			fmt.Fprintf(&b, "Session %d: %s\n%s\n", s.Number, s.Title, strings.Join(lines, "\n"))
		}
	}
	return b.String()
}

// Plotlines renders a summary of all plotlines.
func Plotlines(sessions []Session) string {
	counts := PlotlineNames(sessions)
	names := make([]string, 0, len(counts))
	for n := range counts {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "#%s (%d)\n", n, counts[n])
	}
	return b.String()
}

// Timeline renders entries that carry an in-game time marker, in note order.
func Timeline(sessions []Session) string {
	var b strings.Builder
	for _, s := range sessions {
		for _, e := range s.Entries {
			if e.When != "" {
				fmt.Fprintf(&b, "%s | S%d | %s\n", e.When, s.Number, e.Text)
			}
		}
	}
	return b.String()
}
