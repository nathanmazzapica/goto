// Package shell provides the shell integration bundled with goto.
package shell

import (
	_ "embed"
	"fmt"

	"github.com/nathanmazzapica/goto/completions"
)

//go:embed tp.sh
var script string

// Init returns shell code suitable for eval in a supported shell.
func Init(name string) (string, error) {
	if name != "bash" && name != "zsh" {
		return "", fmt.Errorf("unsupported shell %q; choose zsh or bash", name)
	}
	if name == "zsh" {
		return script + `
if [[ -o interactive ]]; then
    if (( ! $+functions[compdef] )); then
        autoload -Uz compinit
        compinit -i
    fi
` + completions.Zsh + `
    if (( $+functions[compdef] )); then
        compdef _tp tp
    fi
fi
`, nil
	}
	return script, nil
}

// Install returns setup instructions without changing shell configuration.
func Install(name string) (string, error) {
	if _, err := Init(name); err != nil {
		return "", err
	}
	instructions := fmt.Sprintf(`Add this line to your ~/.%src, replacing any existing tp function:

eval "$(goto init %s)"

Then open a new terminal or run:
source ~/.%src

After updating goto, open a new terminal to load the updated shell integration.
`, name, name, name)
	if name == "zsh" {
		instructions += "Zsh Tab completion is included. Put the eval line after any shell framework or compinit setup.\n"
	}
	return instructions, nil
}
