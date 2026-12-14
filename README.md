# goto: A Terminal Teleporter
A lightweight command-line tool for setting quick navigation markers in your filesystem: rewritten in Go.

Jump instantly between your favorite directories using a simple command:

```bash
goto <marker_name>
# or if you're as lazy as me...
tp <marker_name>
```

## Features
- Save and name directory markers
- Instantly jump to saved locations
- Jump back to previous directory after a teleport
- Suggests similar markers when a marker is missing
- Supports multiple shells

## Demo
WIP

## Installation

### MacOS (Apple Silicon)

```bash
curl -L https://github.com/nathanmazzapica/goto/releases/latest/download/goto-darwin-arm64 \
  -o /usr/local/bin/goto
chmod +x /usr/local/bin/goto
```

### Linux

```bash
curl -L https://github.com/nathanmazzapica/goto/releases/latest/download/goto-linux-amd64 \
  -o /usr/local/bin/goto
chmod +x /usr/local/bin/goto
```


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

Keep the binary on your `PATH`, then open a new terminal or reload your config:

```bash
source ~/.zshrc
# or
source ~/.bashrc
```

The binary now supplies the `tp` function, so future updates only require replacing
the binary and opening a new terminal or reloading your config. Remove any old
`tp` definition so it cannot override the generated function. To remove the
integration, delete the eval line and open a new terminal.

Shell integration is needed because an external program cannot change its parent
shell's directory. `goto init` prints only shell code and does not read or write
markers. Errors go to stderr; if navigation fails or returns an empty or invalid
destination, `tp` leaves your directory unchanged and returns a failure status.

`init` is reserved for shell initialization and cannot be used for new markers.
Existing markers named `init` remain accessible with `tp -- init`.
`install` is also a setup command; use `tp -- install` to navigate to a marker
with that name.

## Usage

| Command                        | Description                         |
|-------------------------------|-------------------------------------|
| `tp --add <name>` or `-a`     | Adds a marker <name> for the current dir   |
| `tp <name>`                   | Teleports to the saved directory pointed to by marker <name>    |
| `tp --list` or `-l`           | Lists all saved markers             |
| `tp --list --list-format box` | Sets list output to `auto`, `box`, or `plain` |
| `tp --list --width 80`        | Overrides terminal width for boxed list output |
| `tp --delete <name>` or `-d`  | Deletes the saved marker after confirmation |
| `tp -dC <name>`              | Deletes the saved marker without confirmation |
| `tp --recall` or `-r`         | Returns to the previous directory            |
| `tp --print <name>` or `-p`          | Outputs the directory pointed to by <name>|
| `tp --names` or `-n`          | Outputs saved marker names (one per line) |
| `tp --check` or `-c`          | Prints marker names for the current directory |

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

When a marker is missing, `goto` ranks suggestions by similarity. Ties favor
more frequently used markers, then alphabetical order.

### Zsh completion

Zsh completion is included in `eval "$(goto init zsh)"` and updates with the binary.
It calls `goto --names` when you press Tab to suggest matching markers in usage
order for `tp <marker>`, `tp -p <marker>`, or `tp -d <marker>`.

If you previously copied `_tp` to `~/.zfunc`, you can remove that old copy.
Keep any `fpath` or `compinit` configuration used by other completions.
The generated setup reuses an initialized completion system and only registers
completion in interactive Zsh sessions. Bash setup still provides navigation only.

## Examples

Below are some example usages:

### Teleporting & Recalling
```bash
cd ~/github.com/mysuperlongname/my-project-with-a-long-name
tp --add proj

cd ~
tp proj     # instantly jumps back to ~/github.com/mysuperlongname/my-project-with-a-long-name

tp someOtherMarker
tp -r       # instantly returns to the previous directory (in this case home)
```

### Moving a file
```bash
mv file_name $(tp -p proj)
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

## Future Plans
As of right now this tool does everything I need it to do, but as I run in to more problems I think fit in this problem domain, I'll continue to update it.

## Contributions Welcome
If you have any suggestions or would like to help a young man build something cool, feel free to open an issue or PR.

This repository runs a simple `go fmt ./...` and `staticcheck ./...` for every PR as part of a CI workflow. Please run these commands prior to your pull-request to ensure no tests are failed.
