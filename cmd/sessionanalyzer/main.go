// Command sessionanalyzer reads Pathfinder 2e bulletpoint session notes and
// prints recaps, plotline views and timelines.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/Attercap/sessionanalyzer/internal/notes"
)

const usage = `usage: sessionanalyzer <notes file|dir> <command> [args]

commands:
  recap [N]       recap of session N (default: latest)
  plotlines       list #tags, or frequently mentioned names if untagged
  plotline NAME   all notes mentioning NAME (or tagged #NAME), by session
  timeline        in-game dates with session and a summary
`

func load(path string) ([]notes.Session, error) {
	var files []string
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.IsDir() {
		for _, ext := range []string{"*.md", "*.txt"} {
			m, _ := filepath.Glob(filepath.Join(path, ext))
			files = append(files, m...)
		}
		sort.Strings(files)
	} else {
		files = []string{path}
	}
	var all []notes.Session
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil {
			return nil, err
		}
		s, err := notes.ParseSession(fh, f)
		fh.Close()
		if err != nil {
			return nil, err
		}
		all = append(all, s)
	}
	notes.Number(all)
	return all, nil
}

func run(args []string) (string, error) {
	if len(args) < 2 {
		return "", fmt.Errorf("%s", usage)
	}
	sessions, err := load(args[0])
	if err != nil {
		return "", err
	}
	switch args[1] {
	case "recap":
		if len(sessions) == 0 {
			return "", fmt.Errorf("no sessions found")
		}
		s := sessions[len(sessions)-1]
		if len(args) > 2 {
			n, err := strconv.Atoi(args[2])
			if err != nil {
				return "", fmt.Errorf("invalid session number %q", args[2])
			}
			var ok bool
			if s, ok = notes.FindSession(sessions, n); !ok {
				return "", fmt.Errorf("session %d not found", n)
			}
		}
		return notes.Recap(s), nil
	case "plotlines":
		return notes.Plotlines(sessions), nil
	case "plotline":
		if len(args) < 3 {
			return "", fmt.Errorf("plotline requires a name")
		}
		return notes.Plotline(sessions, strings.Join(args[2:], " ")), nil
	case "timeline":
		return notes.Timeline(sessions), nil
	}
	return "", fmt.Errorf("unknown command %q\n%s", args[1], usage)
}

func main() {
	out, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(out)
}
