package notes

import (
	"strings"
	"testing"
)

const sample = `ignored
# Session 1: Hook
- [Day 1] Arrived in Otari #intro
  - Met the innkeeper
- Found a strange map #Map #intro
# Session 2 - Dungeon
- [Day 3] Entered the dungeon #map
  - Fought goblins
`

func TestParse(t *testing.T) {
	s, err := Parse(strings.NewReader(sample))
	if err != nil || len(s) != 2 {
		t.Fatalf("got %v %v", s, err)
	}
	if s[0].Title != "Hook" || s[1].Title != "Dungeon" {
		t.Errorf("titles: %q %q", s[0].Title, s[1].Title)
	}
	child := s[0].Entries[1]
	if child.Depth != 1 || child.When != "Day 1" || len(child.Plotlines) != 1 || child.Plotlines[0] != "intro" {
		t.Errorf("child not inherited: %+v", child)
	}
	if s[0].Entries[2].When != "" {
		t.Errorf("when leaked: %+v", s[0].Entries[2])
	}
}

func TestViews(t *testing.T) {
	s, _ := Parse(strings.NewReader(sample))
	if got := Plotline(s, "#map"); !strings.Contains(got, "Fought goblins") || !strings.Contains(got, "Found a strange map") {
		t.Errorf("plotline: %s", got)
	}
	if got := Timeline(s); !strings.Contains(got, "Day 3 | S2 | Fought goblins") {
		t.Errorf("timeline: %s", got)
	}
	if got := Plotlines(s); !strings.Contains(got, "#intro (3)") {
		t.Errorf("plotlines: %s", got)
	}
	if _, ok := FindSession(s, 2); !ok {
		t.Error("session 2 missing")
	}
	if !strings.Contains(Recap(s[0]), "  - Met the innkeeper") {
		t.Error("recap indent")
	}
}
