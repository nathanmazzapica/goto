package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShellSetup(t *testing.T) {
	tests := []struct {
		name, shell, contains string
		args                  []string
		fail                  bool
	}{
		{"init zsh", "", "function tp() {", []string{"init", "zsh"}, false},
		{"init bash", "", "function tp() {", []string{"init", "bash"}, false},
		{"detect zsh", "/bin/zsh", "function tp() {", []string{"init"}, false},
		{"install zsh", "", `eval "$(goto init zsh)"`, []string{"install", "zsh"}, false},
		{"install bash", "", `eval "$(goto init bash)"`, []string{"install", "bash"}, false},
		{"detect bash", "/bin/bash", `eval "$(goto init bash)"`, []string{"install"}, false},
		{"explicit shell overrides environment", "/bin/fish", `eval "$(goto init zsh)"`, []string{"install", "zsh"}, false},
		{"init help", "", "Usage: goto init", []string{"init", "--help"}, false},
		{"install help", "", "Usage: goto install", []string{"install", "-h"}, false},
		{"unsupported init shell", "", "unsupported shell", []string{"init", "fish"}, true},
		{"unsupported install shell", "/bin/fish", "unsupported shell", []string{"install"}, true},
		{"missing shell", "", "cannot detect shell", []string{"init"}, true},
		{"extra arguments", "", "usage: goto install", []string{"install", "zsh", "extra"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("SHELL", tt.shell)
			var stdout, stderr strings.Builder
			code := run(tt.args, strings.NewReader(""), &stdout, &stderr)
			if tt.fail {
				if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), tt.contains) {
					t.Fatalf("exit %d, stdout = %q, stderr = %q; want error %q", code, stdout.String(), stderr.String(), tt.contains)
				}
			} else if code != 0 || stderr.Len() != 0 || !strings.Contains(stdout.String(), tt.contains) {
				t.Fatalf("exit %d, stdout = %q, stderr = %q; want %q", code, stdout.String(), stderr.String(), tt.contains)
			}
			entries, err := os.ReadDir(home)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 0 {
				t.Errorf("shell setup wrote files in HOME: %v", entries)
			}
		})
	}
}

func TestShellSetupIgnoresMarkerStorage(t *testing.T) {
	home := t.TempDir()
	// A broken config path would fail normal CLI startup, but not shell startup.
	config := filepath.Join(home, ".config")
	if err := os.WriteFile(config, []byte("blocked"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	for _, command := range []string{"init", "install"} {
		runGoto(t, command, "zsh")
	}
}

func TestAddRejectsInitMarkerName(t *testing.T) {
	for _, flag := range []string{"--add", "-a"} {
		t.Run(flag, func(t *testing.T) {
			home := t.TempDir()
			data := "existing:" + home + ":3"
			writeRawMarkers(t, home, data)
			t.Setenv("HOME", home)
			var stdout, stderr strings.Builder
			if code := run([]string{flag, "init"}, strings.NewReader(""), &stdout, &stderr); code != 1 {
				t.Fatalf("expected exit 1, got %d", code)
			}
			if stdout.Len() != 0 || stderr.String() != "init is reserved for shell initialization\n" {
				t.Fatalf("unexpected output: stdout = %q, stderr = %q", stdout.String(), stderr.String())
			}
			after, err := os.ReadFile(filepath.Join(home, ".config", "goto", ".markers"))
			if err != nil {
				t.Fatal(err)
			}
			if string(after) != data {
				t.Fatalf("rejected marker changed saved data: %q", after)
			}
		})
	}
}

func TestExistingSetupCommandMarkerNames(t *testing.T) {
	home := t.TempDir()
	writeRawMarkers(t, home, "init:"+home+":0\ninstall:"+home+":0")
	t.Setenv("HOME", home)
	for _, name := range []string{"init", "install"} {
		if output := runGoto(t, "--", name); output != home+"\n" {
			t.Fatalf("escaped marker %s: output = %q", name, output)
		}
	}
}

// Real shells need a command they can invoke. Reuse the current test executable
// and pass everything after -- directly to run.
const shellGoto = `goto() { "$GOTO_TEST_BINARY" '-test.run=^TestShellCLIProcess$' -- "$@"; }`

func shellTestEnv(t *testing.T, home string) []string {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return append(os.Environ(), "HOME="+home, "GOTO_TEST_BINARY="+executable)
}

func TestShellCLIProcess(t *testing.T) {
	if os.Getenv("GOTO_TEST_BINARY") == "" {
		return
	}
	os.Exit(run(flag.Args(), os.Stdin, os.Stdout, os.Stderr))
}
