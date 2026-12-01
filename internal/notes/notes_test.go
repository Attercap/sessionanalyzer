package notes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `* Before any date heading

2-Gozran-4721
* Entered the dungeon
** Fought goblins
*** Looted Keen rune
Orchid read aloud: "Hello."
[Edge Counter: Rikiina - 2]

2-Gozran-4721 (Continued)
* Made camp #camp
** Slept

Abadius 22
* Back in town

TO BE CONTINUED!
`

func TestParseSession(t *testing.T) {
	s, err := ParseSession(strings.NewReader(sample), "/x/20220205.txt")
	if err != nil || s.Date != "20220205" {
		t.Fatalf("%v %+v", err, s)
	}
	e := s.Entries
	if len(e) != 9 {
		t.Fatalf("entries: %d %+v", len(e), e)
	}
	if e[0].When != "" || e[1].When != "2-Gozran-4721" || e[6].When != "2-Gozran-4721" || e[8].When != "22-Abadius" {
		t.Errorf("when: %+v", e)
	}
	if e[3].Depth != 2 || e[4].Kind != Prose || e[5].Kind != OOC || e[5].Text != "Edge Counter: Rikiina - 2" {
		t.Errorf("kinds: %+v", e)
	}
	if len(e[7].Plotlines) != 1 || e[7].Plotlines[0] != "camp" {
		t.Errorf("tag inherit: %+v", e[7])
	}
}

func TestViews(t *testing.T) {
	a, _ := ParseSession(strings.NewReader(sample), "20220212.txt")
	b, _ := ParseSession(strings.NewReader("1-Pharast-4721\n* Goblins again\n"), "20220205.txt")
	all := []Session{a, b}
	Number(all)
	if all[0].Date != "20220205" || all[1].Number != 2 {
		t.Fatalf("numbering: %+v", all)
	}
	if got := Plotline(all, "goblins"); !strings.Contains(got, "Fought goblins") || !strings.Contains(got, "Goblins again") {
		t.Errorf("plotline: %s", got)
	}
	if got := Timeline(all); !strings.Contains(got, "2-Gozran-4721 | S2 | 7 notes") {
		t.Errorf("timeline: %s", got)
	}
	if got := Recap(all[1]); !strings.Contains(got, "    - Looted Keen rune") && !strings.Contains(got, "    - Looted") {
		t.Errorf("recap: %s", got)
	}
}

func TestRealNotes(t *testing.T) {
	files, _ := filepath.Glob("../../sessions/*.txt")
	if len(files) == 0 {
		t.Skip("no sessions dir")
	}
	for _, f := range files {
		fh, _ := os.Open(f)
		s, err := ParseSession(fh, f)
		fh.Close()
		if err != nil || len(s.Entries) == 0 {
			t.Errorf("%s: %v, %d entries", f, err, len(s.Entries))
		}
	}
}
