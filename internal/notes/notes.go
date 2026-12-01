// Package notes parses bulletpoint session notes and builds recaps,
// plotline views and timelines.
//
// Each notes file is one real-world session, named YYYYMMDD.txt. Inside a
// file, "D-Month-Year" lines (optionally followed by "(continued)" etc.) set
// the in-game date for the bullets below them. Bullets start with "*"; extra
// stars ("**", "***") nest under the previous bullet. Lines wrapped in [..]
// are out-of-game notes, and other plain lines are kept as prose.
package notes

import (
	"bufio"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Kind classifies a line of notes.
type Kind int

const (
	Bullet Kind = iota // "*" bullet
	OOC                // [bracketed] out-of-game note
	Prose              // plain unbulleted line (e.g. read-aloud text)
)

// Entry is one line of notes.
type Entry struct {
	Text      string
	Depth     int // 0 for "*", 1 for "**", ...
	Kind      Kind
	When      string   // in-game date heading in effect, e.g. "2-Gozran-4721"
	Plotlines []string // optional #tags, inherited from parent bullets
}

// Session is one notes file.
type Session struct {
	Number  int    // 1-based position in chronological order
	Date    string // real-world date from the file name (YYYYMMDD), if known
	Entries []Entry
}

// Title returns a display title for the session.
func (s Session) Title() string {
	d := s.Date
	if len(d) == 8 {
		d = d[:4] + "-" + d[4:6] + "-" + d[6:]
	}
	if d == "" {
		return fmt.Sprintf("Session %d", s.Number)
	}
	return fmt.Sprintf("Session %d (%s)", s.Number, d)
}

var (
	bulletRe = regexp.MustCompile(`^\s*(\*+)\s*(.*)$`)
	dateRe   = regexp.MustCompile(`^(\d{1,2})-([A-Za-z]+)-(\d{3,5})\s*(?:\(([^)]*)\))?\s*$`)
	altDate  = regexp.MustCompile(`^([A-Za-z]+)\s+(\d{1,2})$`)
	tagRe    = regexp.MustCompile(`#([\p{L}\p{N}_-]+)`)
	fileRe   = regexp.MustCompile(`^(\d{8})`)
)

// ParseSession reads one notes file. name is the file name, used for the date.
func ParseSession(r io.Reader, name string) (Session, error) {
	var s Session
	if m := fileRe.FindString(filepath.Base(name)); m != "" {
		s.Date = m
	}
	var when string
	var tagStack [][]string
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		raw := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if raw == "" || strings.EqualFold(strings.Trim(raw, "!. "), "to be continued") {
			continue
		}
		if m := dateRe.FindStringSubmatch(raw); m != nil {
			when = fmt.Sprintf("%s-%s-%s", m[1], m[2], m[3])
			continue
		}
		if m := altDate.FindStringSubmatch(raw); m != nil {
			when = m[2] + "-" + m[1]
			continue
		}
		e := Entry{When: when, Kind: Prose, Text: raw}
		if m := bulletRe.FindStringSubmatch(sc.Text()); m != nil {
			e.Kind, e.Depth, e.Text = Bullet, len(m[1])-1, strings.TrimSpace(m[2])
		} else if strings.HasPrefix(raw, "[") {
			e.Kind = OOC
			e.Text = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(raw, "["), "]"))
		}
		if e.Text == "" {
			continue
		}
		var tags []string
		for _, t := range tagRe.FindAllStringSubmatch(e.Text, -1) {
			tags = append(tags, strings.ToLower(t[1]))
		}
		if e.Kind == Bullet {
			if e.Depth > len(tagStack) {
				e.Depth = len(tagStack)
			}
			tagStack = tagStack[:e.Depth]
			if e.Depth > 0 {
				tags = append(append([]string{}, tagStack[e.Depth-1]...), tags...)
			}
			tags = unique(tags)
			tagStack = append(tagStack, tags)
		}
		e.Plotlines = tags
		s.Entries = append(s.Entries, e)
	}
	return s, sc.Err()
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

// Number sorts sessions by date and assigns 1-based numbers.
func Number(sessions []Session) {
	sort.SliceStable(sessions, func(i, j int) bool { return sessions[i].Date < sessions[j].Date })
	for i := range sessions {
		sessions[i].Number = i + 1
	}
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

func render(e Entry) string {
	switch e.Kind {
	case OOC:
		return "[" + e.Text + "]"
	case Prose:
		return e.Text
	}
	return strings.Repeat("  ", e.Depth) + "- " + e.Text
}

// Recap renders the session's notes grouped by in-game date.
func Recap(s Session) string {
	var b strings.Builder
	b.WriteString(s.Title() + "\n")
	last := "\x00"
	for _, e := range s.Entries {
		if e.When != last {
			last = e.When
			if e.When != "" {
				fmt.Fprintf(&b, "\n%s\n", e.When)
			}
		}
		b.WriteString(render(e) + "\n")
	}
	return b.String()
}

// matches reports whether the entry belongs to the plotline: a #tag match
// or a case-insensitive word/phrase match in the text.
func matches(e Entry, name string) bool {
	for _, t := range e.Plotlines {
		if t == name {
			return true
		}
	}
	return containsFold(e.Text, name)
}

func containsFold(text, name string) bool {
	return strings.Contains(strings.ToLower(text), name)
}

// Plotline renders every entry mentioning the term (or tagged with it),
// grouped by session and in-game date.
func Plotline(sessions []Session, name string) string {
	name = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "#")))
	var b strings.Builder
	fmt.Fprintf(&b, "Plotline: %s\n", name)
	if name == "" {
		return b.String()
	}
	for _, s := range sessions {
		var lines []string
		last := "\x00"
		for _, e := range s.Entries {
			if !matches(e, name) {
				continue
			}
			if e.When != last && e.When != "" {
				lines = append(lines, "  "+e.When)
			}
			last = e.When
			lines = append(lines, "    "+strings.TrimSpace(render(e)))
		}
		if len(lines) > 0 {
			fmt.Fprintf(&b, "\n%s\n%s\n", s.Title(), strings.Join(lines, "\n"))
		}
	}
	return b.String()
}

// Plotlines lists #tags if the notes use any; otherwise it lists the most
// frequently mentioned proper names as candidate plotlines.
func Plotlines(sessions []Session) string {
	counts := map[string]int{}
	for _, s := range sessions {
		for _, e := range s.Entries {
			for _, t := range e.Plotlines {
				counts[t]++
			}
		}
	}
	frequent := false
	for _, v := range counts {
		frequent = frequent || v >= 3
	}
	if !frequent {
		counts = properNames(sessions)
	}
	type kv struct {
		k string
		v int
	}
	var list []kv
	for k, v := range counts {
		if v >= 3 {
			list = append(list, kv{k, v})
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].v != list[j].v {
			return list[i].v > list[j].v
		}
		return list[i].k < list[j].k
	})
	var b strings.Builder
	for _, x := range list {
		fmt.Fprintf(&b, "%s (%d)\n", x.k, x.v)
	}
	return b.String()
}

// properNames counts capitalized words that are not sentence-initial.
func properNames(sessions []Session) map[string]int {
	counts := map[string]int{}
	for _, s := range sessions {
		for _, e := range s.Entries {
			words := strings.FieldsFunc(e.Text, func(r rune) bool {
				return !unicode.IsLetter(r) && r != '\'' && r != '-'
			})
			for i, w := range words {
				w = strings.TrimSuffix(w, "'s")
				if i == 0 || len([]rune(w)) < 4 || !unicode.IsUpper([]rune(w)[0]) || w == strings.ToUpper(w) {
					continue
				}
				counts[strings.ToLower(w)]++
			}
		}
	}
	return counts
}

// Timeline lists each in-game date with the session(s) it appears in and a
// short summary of its first entry.
func Timeline(sessions []Session) string {
	var b strings.Builder
	for _, s := range sessions {
		seen := map[string]bool{}
		for _, e := range s.Entries {
			if e.When == "" || seen[e.When] {
				continue
			}
			seen[e.When] = true
			n := 0
			for _, x := range s.Entries {
				if x.When == e.When {
					n++
				}
			}
			fmt.Fprintf(&b, "%s | S%d | %d notes | %s\n", e.When, s.Number, n, truncate(e.Text, 80))
		}
	}
	return b.String()
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
