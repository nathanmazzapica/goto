# CLAUDE.md

## Development

Use Go 1.25 or newer. Run these commands from the repository root.

```sh
go install ./cmd/goto             # Install into the Go binary directory
go build -o bin/goto ./cmd/goto   # Build a local copy
go fmt ./...
staticcheck ./...
go test ./...
```

Install Staticcheck with `go install honnef.co/go/tools/cmd/staticcheck@latest`.
See [AGENTS.md](AGENTS.md) for focused tests, benchmarks, and repository conventions.

## Architecture

- `cmd/goto/main.go` passes arguments and standard streams to `run` in
  `cmd/goto/run.go` and exits with the returned status. CLI tests call `run`
  directly. Bash and Zsh integration tests reuse the Go test executable.
- `internal/shell` embeds the shared `tp.sh` function and Zsh completion.
  `goto` prints a destination and `tp` changes the shell's directory.
  `goto init` and `goto install` skip marker storage.
- `internal/marker` stores one `name:path:usage` record per line in
  `~/.config/goto/.markers`. Legacy two-field records default to zero usage.
  `Add` rejects duplicates and leaves saving to the caller. `Delete` saves
  immediately. The CLI reserves `previous` for recall.
- `internal/suggestion` ranks missing-marker suggestions by similarity,
  usage, then name. `internal/similarity` provides Jaccard and
  Damerau-Levenshtein scoring. The Jaccard bitset falls back to rune sets
  for non-ASCII input.
- `cmd/similarity` is a separate command that finds each algorithm's closest
  match in a file of words.
