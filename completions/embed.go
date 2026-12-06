// Package completions bundles shell completion scripts with the binary.
package completions

import _ "embed"

//go:embed _tp
var Zsh string
