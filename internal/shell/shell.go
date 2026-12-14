// Package shell provides the shell integration bundled with goto.
package shell

import (
	_ "embed"
	"fmt"
)

//go:embed tp.sh
var script string

//go:embed completion.zsh
var completion string

// Init returns shell code suitable for eval in a supported shell.
func Init(name string) (string, error) {
	switch name {
	case "bash":
		return script, nil
	case "zsh":
		return script + "\n" + completion, nil
	default:
		return "", fmt.Errorf("unsupported shell %q; choose zsh or bash", name)
	}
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
