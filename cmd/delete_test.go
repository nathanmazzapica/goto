package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeleteConfirmation(t *testing.T) {
	binary, cleanup := buildGotoBinary(t)
	t.Cleanup(cleanup)
	for _, tt := range []struct {
		name, input              string
		args                     []string
		deleted, prompt, failure bool
	}{
		{name: "yes", input: "y\n", args: []string{"-d", "project"}, deleted: true, prompt: true},
		{name: "long yes", input: " YES \n", args: []string{"--delete", "project"}, deleted: true, prompt: true},
		{name: "no", input: "n\n", args: []string{"-d", "project"}, prompt: true},
		{name: "empty", input: "\n", args: []string{"-d", "project"}, prompt: true},
		{name: "EOF", args: []string{"-d", "project"}, prompt: true},
		{name: "invalid", input: "maybe\ny\n", args: []string{"-d", "project"}, prompt: true},
		{name: "bypass", args: []string{"-dC", "project"}, deleted: true},
		{name: "combined bypass", args: []string{"-d", "-dC", "project"}, deleted: true},
		{name: "missing", args: []string{"-d", "missing"}, failure: true},
		{name: "bypass missing", args: []string{"-dC", "missing"}, failure: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			const original = "project:/some project:3\nother:/other:2"
			writeRawMarkers(t, home, original)
			cmd := exec.Command(binary, tt.args...)
			cmd.Env = setEnv(os.Environ(), "HOME", home)
			cmd.Stdin = strings.NewReader(tt.input)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			stdout, err := cmd.Output()
			if (err != nil) != tt.failure {
				t.Fatalf("error = %v; stderr: %s", err, stderr.String())
			}
			prompt := "Are you sure you want to delete project -> /some project [y/N] "
			if strings.Contains(stderr.String(), prompt) != tt.prompt {
				t.Errorf("unexpected prompt: %q", stderr.String())
			}
			data, err := os.ReadFile(filepath.Join(home, ".config", "goto", ".markers"))
			if err != nil {
				t.Fatal(err)
			}
			want := original
			if tt.deleted {
				want = "other:/other:2"
			}
			if string(data) != want {
				t.Errorf("markers = %q, want %q", data, want)
			}
			if tt.deleted {
				if string(stdout) != "Successfully deleted marker <project>!\n" {
					t.Errorf("stdout = %q", stdout)
				}
			} else if len(stdout) != 0 {
				t.Errorf("stdout = %q", stdout)
			}
		})
	}
}
