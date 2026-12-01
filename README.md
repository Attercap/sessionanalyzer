# sessionanalyzer
A tool that reads session notes for a campaign for easier recap and relationship lookups.

## Usage

    go run ./cmd/sessionanalyzer <notes file|dir> recap [N]
    go run ./cmd/sessionanalyzer <notes file|dir> plotlines
    go run ./cmd/sessionanalyzer <notes file|dir> plotline <name>
    go run ./cmd/sessionanalyzer <notes file|dir> timeline

Notes format (see `sessions/`): one file per real session, named `YYYYMMDD.txt`.

    2-Gozran-4721 (Continued)   <- in-game date heading; sets the date for bullets below
    * A bullet
    ** A nested bullet (more stars = deeper)
    [Out-of-game note]
    Plain lines are kept as prose

`plotline NAME` matches any note mentioning NAME (case-insensitive) or tagged `#NAME`.
`plotlines` lists `#tags` if used, otherwise the most-mentioned proper names.
