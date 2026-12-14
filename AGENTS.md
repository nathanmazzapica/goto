# AGENTS.md

This file guides agentic coding assistants working in this repository.

## Project summary
- `goto` is a Go CLI for bookmarking directories and printing destinations.
- Entry point: `cmd/goto/main.go`.
- Marker storage: `internal/marker` reads/writes `~/.config/goto/.markers`.
- CLI prints paths to stdout so the `tp` shell function can `cd`.

## Commands
### Build
- Run commands from the repository root with Go 1.25 or newer.
- `go install ./cmd/goto` installs the CLI in the Go binary directory.
- `go build -o bin/goto ./cmd/goto` builds a local copy.
- `go run ./cmd/similarity <word> <filename>` runs the standalone comparison tool.

### Format
- `go fmt ./...` (required in CI per README).

### Lint
- `staticcheck ./...` (required in CI per README).
- Install with `go install honnef.co/go/tools/cmd/staticcheck@latest` if needed.

### Test
- `go test ./...` runs all tests.
- `go test ./cmd/goto` runs the CLI tests only.
- Single test (regex):
  - `go test ./cmd/goto -run '^TestMigrateOldMarkers_OldFileDoesNotExist$'`
- Single test group:
  - `go test ./cmd/goto -run '^TestMigrateOldMarkers_'`
- Benchmarks:
  - `go test ./cmd/goto -bench BenchmarkSortKeys -run '^$'`
  - `go test ./internal/similarity ./internal/suggestion -bench . -benchmem -run '^$'`

## Code style
### Formatting
- Use `gofmt`-compatible formatting; run `go fmt ./...` before final output.
- Use tabs for indentation (default Go formatting).

### Imports
- Standard library imports first, then blank line, then module imports.
- Keep imports minimal; remove unused imports.
- Use canonical Go import paths (no relative imports).

### Naming
- Use Go naming conventions (camel case, exported `CamelCase`).
- Error variables should be named `ErrSomething` and exported only if needed.
- Keep function names verbs for actions (`LoadMarkers`, `SaveMarkers`).
- Avoid one-letter names except common loop indices.

### Types and data structures
- Prefer standard library types and minimal custom types unless necessary.
- Use `marker.MarkerMap` keyed by name. Each `marker.Marker` carries `Name`, `Path`, and `Usage`.
- Use slices for ordered output and sort with `sort.Strings`.

### Error handling
- Return errors up the call chain; avoid panics.
- Wrap with context using `fmt.Errorf("context: %w", err)` where helpful.
- Use `os.IsNotExist` checks for filesystem conditions.
- CLI commands should print human-readable errors to stderr and return an exit code from `run`. Only `main` calls `os.Exit` in production.
- Non-fatal conditions in CLI can print warnings and continue.

### File operations
- Marker file lives at `~/.config/goto/.markers`.
- Directory creation uses `os.MkdirAll(path, 0o700)`.
- Marker file permissions are `0o600` (keep sensitive by default).
- Use `#nosec G304` when file paths are not user-controlled, as seen in `cmd/goto/run.go`.
- Avoid changing permissions or paths without updating related tests.

### CLI behavior
- The CLI prints destination paths to stdout when teleporting.
- `--print` should only output the path, no extra text.
- `--list` defaults to alphabetical order, with boxed output on a terminal and tab-separated rows when piped.
- `--recall` uses the reserved `previous` marker. Named lookups, including `--print`, update usage and recall.
- Missing markers produce suggestions on stderr. Sort by descending similarity, descending usage, then ascending name.
- `--add` and `--delete` operate on the last CLI arg as the marker name.
- Errors should be user-facing and short; avoid stack traces.

### Marker file format
- Write one `name:path:usage` record per line. Read legacy `name:path` records with zero usage.
- Marker names are unique map keys; later entries overwrite earlier ones.
- Reject colons in names and paths. Usage must be a nonnegative integer.
- When writing, preserve newline-separated pairs with no trailing newline.

### Paths and filesystem
- Always use `filepath.Join` for building paths.
- Use `os.UserHomeDir` to resolve the home directory.
- `LoadMarkers` should tolerate empty files (no markers).
- Use `os.IsNotExist` to distinguish missing files.

### Logging and output
- Use the streams passed to `run` for prompts, input, output, and errors.
- Avoid noisy debug logging; keep stdout clean for shell usage.

### CLI argument handling
- Handle `init` and `install` before touching marker storage.
- For marker commands, use a fresh `flag.FlagSet` and parse arguments once per call to `run`.
- The last CLI argument is the marker name target.
- Exit after handling `--list`, `--add`, `--delete`, or `--recall`.
- Keep `--print` output clean for shell capture.

### Migration and recall
- `ensureDotFiles` must create config dir and open the markers file.
- `migrateOldMarkers` copies old data only when new file is empty or missing.
- Treat missing old file as a no-op; use `os.IsNotExist` checks.
- `setRecall` updates the `previous` marker before navigation.

## Testing guidance
- Call `run` directly with test streams for CLI tests. Shell integration tests reuse the Go test executable.
- `go test ./internal/suggestion -run '^TestSuggestionAccuracy$' -v -count=1` reports ranking metrics on sample queries.
- Tests for migration logic live in `cmd/goto/goto_test.go`.
- New tests should prefer `t.TempDir()` for filesystem isolation.
- Avoid writing to real user paths in tests.
- Use table-driven tests for multiple similar cases.

## Review checklist
- Run `go fmt ./...` before final output.
- Run `staticcheck ./...` when possible.
- Run `go test ./...` or at least `go test ./cmd/goto`.
- Keep `--print` output path-only.
- Preserve marker file permissions and directory mode.
- Update README when flags or output change.

## Commit messages
- Use Conventional Commit style prefixes (e.g., `feat: ...`, `fix: ...`, `docs: ...`, `chore: ...`, `refactor: ...`, `test: ...`, `perf: ...`, `ci: ...`, `build: ...`, `revert: ...`).
- Follow https://www.conventionalcommits.org/en/v1.0.0/ for structure and examples.

## Security considerations
- Keep marker data local; do not add network calls.
- Avoid writing to arbitrary paths without validation.
- Preserve `#nosec G304` annotations where required.
- Do not log marker paths unless needed for output.

## Repository structure
- `cmd/goto/` contains the CLI entry point and CLI tests/benchmarks.
- `internal/marker/` contains marker CRUD logic and file I/O.
- `cmd/similarity/` compares a query with words in a file.
- `internal/shell/` embeds `tp.sh` and `completion.zsh`.
- `internal/similarity/` scores strings and `internal/suggestion/` ranks marker matches.
- `internal/ui/` formats marker listings.

## Dependencies
- Check `go.mod` for the Go version and dependencies. Shell integration supports Bash and Zsh.
- Keep new dependencies minimal and justify them if added.

## Documentation notes
- Update README if user-facing commands or flags change.
- Keep CLI examples in sync with actual behavior.

## Cursor/Copilot rules
- No `.cursor/rules`, `.cursorrules`, or `.github/copilot-instructions.md` found.
