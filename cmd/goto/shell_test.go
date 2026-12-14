package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestShellSetup(t *testing.T) {
	binaryPath, cleanup := buildGotoBinary(t)
	t.Cleanup(cleanup)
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
			cmd := exec.Command(binaryPath, tt.args...)
			cmd.Env = setEnv(os.Environ(), "HOME", home)
			cmd.Env = setEnv(cmd.Env, "SHELL", tt.shell)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			stdout, err := cmd.Output()
			if tt.fail {
				if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
					t.Fatalf("expected exit 1, got %v", err)
				}
				if len(stdout) != 0 || !strings.Contains(stderr.String(), tt.contains) {
					t.Fatalf("stdout = %q, stderr = %q; want error %q", stdout, stderr.String(), tt.contains)
				}
			} else if err != nil || stderr.Len() != 0 || !strings.Contains(string(stdout), tt.contains) {
				t.Fatalf("error = %v, stdout = %q, stderr = %q; want %q", err, stdout, stderr.String(), tt.contains)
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
	binaryPath, cleanup := buildGotoBinary(t)
	t.Cleanup(cleanup)
	home := t.TempDir()
	// A broken config path would fail normal CLI startup, but not shell startup.
	config := filepath.Join(home, ".config")
	if err := os.WriteFile(config, []byte("blocked"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, command := range []string{"init", "install"} {
		if output, err := runGoto(t, binaryPath, home, command, "zsh"); err != nil {
			t.Fatalf("%s failed: %v, output: %s", command, err, output)
		}
	}
}

func TestAddRejectsInitMarkerName(t *testing.T) {
	binaryPath, cleanup := buildGotoBinary(t)
	t.Cleanup(cleanup)
	for _, flag := range []string{"--add", "-a"} {
		t.Run(flag, func(t *testing.T) {
			home := t.TempDir()
			data := "existing:" + home + ":3"
			writeRawMarkers(t, home, data)
			cmd := exec.Command(binaryPath, flag, "init")
			cmd.Env = setEnv(os.Environ(), "HOME", home)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			stdout, err := cmd.Output()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
				t.Fatalf("expected exit 1, got %v", err)
			}
			if len(stdout) != 0 || stderr.String() != "init is reserved for shell initialization\n" {
				t.Fatalf("unexpected output: stdout = %q, stderr = %q", stdout, stderr.String())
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
	binaryPath, cleanup := buildGotoBinary(t)
	t.Cleanup(cleanup)
	home := t.TempDir()
	writeRawMarkers(t, home, "init:"+home+":0\ninstall:"+home+":0")
	for _, name := range []string{"init", "install"} {
		output, err := runGoto(t, binaryPath, home, "--", name)
		if err != nil || output != home+"\n" {
			t.Fatalf("escaped marker %s: output = %q, error = %v", name, output, err)
		}
	}
}
