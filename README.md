# sessionanalyzer
A tool that reads session notes for a campaign for easier recap and relationship lookups.

## Usage

    go run ./cmd/sessionanalyzer <notes file|dir> recap [N]
    go run ./cmd/sessionanalyzer <notes file|dir> plotlines
    go run ./cmd/sessionanalyzer <notes file|dir> plotline <name>
    go run ./cmd/sessionanalyzer <notes file|dir> timeline

Notes format (Markdown bullets):

    # Session 1: The Hook
    - [Day 1] Arrived in Otari #intro
      - Child bullets inherit the parent's #tags and [time]
