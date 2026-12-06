package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestZshCompletionSetup(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh unavailable")
	}
	binaryPath, cleanup := buildGotoBinary(t)
	t.Cleanup(cleanup)
	for _, mode := range []string{"fresh", "initialized", "noninteractive"} {
		t.Run(mode, func(t *testing.T) {
			home := t.TempDir()
			code, err := runGoto(t, binaryPath, home, "init", "zsh")
			if err != nil {
				t.Fatal(err)
			}
			initPath := filepath.Join(home, "init.zsh")
			if err := os.WriteFile(initPath, []byte(code), 0o600); err != nil {
				t.Fatal(err)
			}
			// No copied _tp file is installed in this isolated shell.
			script := `
goto() { "$GOTO_TEST_BINARY" "$@"; }
if [[ $GOTO_TEST_MODE == initialized ]]; then
    autoload -Uz compinit
    compinit -i -D || exit 10
    compinit() { print -u2 'unexpected compinit'; return 11; }
fi
source "$GOTO_TEST_INIT" || exit 12
(( $+functions[tp] )) || exit 13
if [[ $GOTO_TEST_MODE == noninteractive ]]; then
    (( ! $+functions[compdef] && ! $+functions[_tp] )) || exit 14
    exit 0
fi
(( $+functions[compdef] && $+functions[_tp] )) || exit 15
[[ ${_comps[tp]} == _tp ]] || exit 16
[[ ! -e $HOME/.config/goto ]] || exit 17
# Reloading must reuse completion, preserve other commands, and refresh _tp.
compdef _files goto_test_other
compinit() { print -u2 'unexpected compinit'; return 18; }
_tp() { print -u2 'stale completion'; return 19; }
source "$GOTO_TEST_INIT" || exit 20
[[ ${_comps[tp]} == _tp && ${_comps[goto_test_other]} == _files ]] || exit 21

# Exercise the registered function with real marker data. Substitute only the
# ZLE-only entry/output helpers so this can run without a terminal widget.
mkdir -p "$HOME/.config/goto"
printf 'project space:/project:2\nprod:/prod:9\nother:/other:99' > "$HOME/.config/goto/.markers"
_arguments() { state=markers; return 1; }
_wanted() { printf '%s\n' "${matches[@]}"; }
PREFIX=pro
"${_comps[tp]}"
`
			args := []string{"-f"}
			if mode != "noninteractive" {
				args = append(args, "-i")
			}
			cmd := exec.Command(zsh, append(args, "-c", script)...)
			cmd.Env = setEnv(os.Environ(), "HOME", home)
			cmd.Env = setEnv(cmd.Env, "ZDOTDIR", home)
			cmd.Env = setEnv(cmd.Env, "GOTO_TEST_INIT", initPath)
			cmd.Env = setEnv(cmd.Env, "GOTO_TEST_BINARY", binaryPath)
			cmd.Env = setEnv(cmd.Env, "GOTO_TEST_MODE", mode)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("shell setup failed: %v; output: %s", err, out)
			}
			want := "prod\nproject space\n"
			if mode == "noninteractive" {
				want = ""
			}
			if string(out) != want {
				t.Errorf("output = %q, want %q", out, want)
			}
		})
	}
}
