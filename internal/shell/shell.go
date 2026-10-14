// Package shell provides the shell integration bundled with goto.
package shell

import (
	_ "embed"
	"fmt"
)

//go:embed tp.sh
var script string

// Init returns shell code suitable for eval in a supported shell.
func Init(name string) (string, error) {
	if name != "bash" && name != "zsh" {
		return "", fmt.Errorf("unsupported shell %q; choose zsh or bash", name)
	}
	return script, nil
}

// Install returns setup instructions without changing shell configuration.
func Install(name string) (string, error) {
	if _, err := Init(name); err != nil {
		return "", err
	}
	return fmt.Sprintf(`Add this line to your ~/.%src, replacing any existing tp function:

eval "$(goto init %s)"

Then open a new terminal or run:
source ~/.%src

After updating goto, open a new terminal to load the updated shell integration.
`, name, name, name), nil
}
