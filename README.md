# goto: A Terminal Teleporter

Save a directory under a short name, then use `tp` to jump back to it from
Bash or Zsh. The `goto` binary prints the destination path. The `tp` shell
function changes your current directory.

## Installation

### From source

With Go 1.25 or newer, run this from the repository root:

```sh
go install ./cmd/goto
```

Make sure your Go binary directory is on `PATH`. Go uses `GOBIN` if set,
otherwise the `bin` directory under your first `GOPATH` entry (usually
`$HOME/go/bin`). Run `command -v goto` to check which binary your shell finds.

### Prebuilt binaries

Check the [releases](https://github.com/nathanmazzapica/goto/releases)
for a binary matching your OS and architecture. Save it as `goto` in a
directory on your `PATH` and make it executable with `chmod +x`. The commands
below describe the current source tree. Older releases may have different
shell setup instructions.

### Shell setup

Run `goto install` to print setup instructions for the shell selected by `$SHELL`,
or choose explicitly with `goto install zsh` or `goto install bash`.
This command prints instructions; it does not edit your configuration.

For **Zsh**, replace your old `tp` function in `~/.zshrc` with:

```sh
eval "$(goto init zsh)"
```

This also enables Tab completion for `tp`. Put the eval line after your shell
framework (such as Oh My Zsh) or any existing `compinit` setup. If completion
has not been initialized, goto initializes it once, ignoring insecure completion
directories. No separate completion file installation is needed.

For **Bash**, add this to `~/.bashrc` instead:

```sh
eval "$(goto init bash)"
```

Open a new terminal or reload the file you edited with `source ~/.zshrc` or
`source ~/.bashrc`. Repeat this after updating the binary. Remove any old
`tp` definition so it cannot override the generated function. To uninstall
the integration, remove the eval line and open a new terminal.

`goto init` prints only shell code and skips marker storage. Errors go to
stderr. If navigation fails or the destination is empty or invalid, `tp`
leaves your directory unchanged and returns a failure status.

New markers cannot use `init` (shell setup) or `previous` (recall).
Existing markers named `init` remain accessible with `tp -- init`.
`install` is also a setup command; use `tp -- install` to navigate to a marker
with that name.

## Usage

| Command | Action |
| --- | --- |
| `tp --add <name>` or `tp -a <name>` | Save the current directory. |
| `tp <name>` | Jump to the saved directory. |
| `tp --recall` or `tp -r` | Return to the previous directory. |
| `tp --print <name>` or `tp -p <name>` | Print the path without changing directories. |
| `tp --list` or `tp -l` | List markers alphabetically. |
| `tp --list --sort usage` | Show the most frequently used markers first. |
| `tp --list --list-format box` | Choose `auto`, `box`, or `plain` output. |
| `tp --list --width 80` | Set the width of the boxed table. |
| `tp --names` or `tp -n` | Print one name per line in descending usage order. |
| `tp --check` or `tp -c` | Find markers for the current directory. |
| `tp --delete <name>` or `tp -d <name>` | Delete a marker after confirmation. |
| `tp -dC <name>` | Delete a marker without confirmation. |

Markers are stored locally in `~/.config/goto/.markers`. Looking up a marker
by name, including with `--print`, updates its usage count and saves the
current directory for recall. The reserved `previous` marker does not accrue usage.

Deletion prompts `Are you sure you want to delete {marker} -> {dir} [y/N]`.
Enter `y` or `yes` (case-insensitive) to confirm; any other answer or no input
cancels deletion. Use `-dC` to bypass the prompt.

List output defaults to `auto`: a boxed table in a terminal, or tab-separated
marker, usage, and destination rows when piped. Put `--list` first when using
these options through `tp`. Boxed output fits the terminal width by hiding the
usage column and shortening long names or paths as needed.

Use `goto --check` (or `tp --check` after shell setup) to
look up the current directory. It prints matching marker names in alphabetical
order, one per line, and exits with status 0. If none match, it prints nothing
and exits with status 1. The reserved `previous` marker is excluded. Symlink
aliases of the same directory also match. Checking does not navigate or change
usage counts or the recall position.

When a marker is missing, `goto` prints up to five suggestions on stderr.
It compares your input with both the marker name and the last component of
its path, keeping the higher similarity score. Ties favor more frequently
used markers, then alphabetical order.

### Zsh completion

Zsh completion is included in `eval "$(goto init zsh)"` and updates with the binary.
It calls `goto --names` when you press Tab to suggest matching markers in usage
order for `tp <marker>`, `tp -p <marker>`, or `tp -d <marker>`.

If you previously copied `_tp` to `~/.zfunc`, you can remove that old copy.
Keep any `fpath` or `compinit` configuration used by other completions.
The generated setup reuses an initialized completion system and only registers
completion in interactive Zsh sessions. Bash setup still provides navigation only.

## Examples

### Save a directory and jump back

Run this from a project directory. Choose an unused marker name.

```sh
tp -a proj
cd ~
tp proj    # Jump to the project directory
tp -r      # Return home
```

### Move a file to a saved directory

```sh
destination=$(tp -p proj) && mv file_name "$destination"
```

### Finding the closest word in a file

Run `go run ./cmd/similarity <word> <filename>` from the repository root.
Jaccard and Damerau-Levenshtein each select their closest match from the
whitespace-separated words in the file. Each algorithm keeps its first match on ties.

```console
$ printf 'dcba abce\n' > words.txt
$ go run ./cmd/similarity abcd words.txt
Jaccard: dcba
Damerau-Levenshtein: abce
```

## Contributing

Pull requests to `main` run formatting checks, Staticcheck, and the Go test
suite. Install Staticcheck with `go install honnef.co/go/tools/cmd/staticcheck@latest`
if needed, then run these checks from the repository root:

```sh
go fmt ./...
staticcheck ./...
go test ./...
```

To inspect suggestion quality on the sample queries, run
`go test ./internal/suggestion -run '^TestSuggestionAccuracy$' -v -count=1`.
It reports top-1, top-3, top-5, and MRR@5 without enforcing a score threshold.
