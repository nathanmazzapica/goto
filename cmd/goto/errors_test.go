package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeRawMarkers(t *testing.T, home, data string) {
	t.Helper()
	dir := filepath.Join(home, ".config", "goto")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".markers"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCLIErrorOutput(t *testing.T) {
	longQuery := strings.Repeat("x", 100)
	longMarker := strings.Repeat("x", 400)
	tests := []struct {
		name, data, message string
		args                []string
		exitCode            int
	}{
		{"no arguments", "", "must pass at least one argument", nil, 1},
		{"unknown flag", "", "flag provided but not defined", []string{"--unknown"}, 2},
		{"missing marker", "", "Marker <missing> does not exist!", []string{"missing"}, 1},
		{"long marker matches by path", longMarker + ":/" + longQuery + ":0", "Did you mean " + longMarker, []string{longQuery}, 1},
		{"print missing marker", "", "Marker <missing> does not exist!", []string{"--print", "missing"}, 1},
		{"invalid sort", "", "invalid sort option", []string{"--list", "--sort", "bad"}, 1},
		{"invalid format", "", "invalid list format", []string{"--list", "--list-format", "bad"}, 1},
		{"delete missing marker", "", "Error deleting marker", []string{"--delete", "missing"}, 1},
		{"reserved name", "", "previous is reserved", []string{"--add", "previous"}, 1},
		{"invalid name", "", "marker names cannot contain ':'", []string{"--add", "bad:name"}, 1},
		{"duplicate name", "existing:/somewhere:3", "marker already exists", []string{"--add", "existing"}, 1},
		{"missing recall", "", "No recall position", []string{"--recall"}, 1},
		{"malformed markers", "broken entry", "Error loading markers", []string{"--list"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			writeRawMarkers(t, home, tt.data)
			t.Setenv("HOME", home)
			var stdout, stderr strings.Builder
			if got := run(tt.args, strings.NewReader(""), &stdout, &stderr); got != tt.exitCode {
				t.Errorf("exit = %d, want %d", got, tt.exitCode)
			}
			if stdout.Len() != 0 {
				t.Errorf("error polluted stdout: %q", stdout.String())
			}
			if !strings.Contains(stderr.String(), tt.message) {
				t.Errorf("stderr = %q, want %q", stderr.String(), tt.message)
			}
		})
	}
}

func TestShellFunction(t *testing.T) {
	// Load the actual generated integration, twice to check repeated initialization.
	script := shellGoto + `
goto_init=$(goto init "$GOTO_TEST_SHELL") || exit $?
eval "$goto_init"
eval "$goto_init"
tp "$@"
tp_status=$?
printf '%s\n' "$PWD" > "$GOTO_TEST_RESULT"
exit "$tp_status"
`
	for _, shell := range []string{"bash", "zsh"} {
		t.Run(shell, func(t *testing.T) {
			shellPath, err := exec.LookPath(shell)
			if err != nil {
				t.Skipf("%s unavailable: %v", shell, err)
			}
			tests := []struct {
				name, markerPath, stdout, stderr string
				args                             []string
				exitCode                         int
				navigate                         bool
			}{
				{name: "no arguments", stderr: "must pass at least one argument", exitCode: 1},
				{name: "unknown flag", args: []string{"--unknown"}, stderr: "flag provided but not defined", exitCode: 2},
				{name: "missing marker", args: []string{"missing"}, stderr: "Marker <missing> does not exist!", exitCode: 1},
				{name: "print failure", args: []string{"--print", "missing"}, stderr: "Marker <missing> does not exist!", exitCode: 1},
				{name: "empty destination", args: []string{"destination name"}, markerPath: "empty", stderr: "destination is not a directory", exitCode: 1},
				{name: "stale destination", args: []string{"destination name"}, markerPath: "missing", stderr: "destination is not a directory", exitCode: 1},
				{name: "empty names", args: []string{"--names"}},
				{name: "unmatched check", args: []string{"--check"}, exitCode: 1},
				{name: "list failure", args: []string{"--list", "--sort", "bad"}, stderr: "invalid sort option", exitCode: 1},
				{name: "navigation with spaces", args: []string{"destination name"}, markerPath: "valid", navigate: true},
				{name: "recall with spaces", args: []string{"--recall"}, markerPath: "recall", navigate: true},
				{name: "print with spaces", args: []string{"--print", "destination name"}, markerPath: "valid", stdout: "destination"},
				{name: "names are not destinations", args: []string{"--names"}, markerPath: "valid", stdout: "destination name\n"},
				{name: "delete bypass is not navigation", args: []string{"-dC", "destination name"}, markerPath: "valid", stdout: "Successfully deleted marker <destination name>!\n"},
				{name: "check is not navigation", args: []string{"--check"}, markerPath: "current", stdout: "destination name\n"},
			}
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					home := t.TempDir()
					work := filepath.Join(home, "work")
					if err := os.Mkdir(work, 0o700); err != nil {
						t.Fatal(err)
					}
					work, err = filepath.EvalSymlinks(work)
					if err != nil {
						t.Fatal(err)
					}
					destination := filepath.Join(work, "destination name")
					if err := os.Mkdir(destination, 0o700); err != nil {
						t.Fatal(err)
					}
					data := ""
					switch tt.markerPath {
					case "empty":
						data = "destination name::0"
					case "missing":
						data = "destination name:" + filepath.Join(work, "missing") + ":0"
					case "valid":
						data = "destination name:" + destination + ":0"
					case "recall":
						data = "previous:" + destination + ":0"
					case "current":
						data = "destination name:" + work + ":0"
					}
					writeRawMarkers(t, home, data)
					resultPath := filepath.Join(home, "result")
					shellArgs := []string{"--noprofile", "--norc"}
					if shell == "zsh" {
						shellArgs = []string{"-f"}
					}
					shellArgs = append(shellArgs, "-c", script, "tp-test")
					cmd := exec.Command(shellPath, append(shellArgs, tt.args...)...)
					cmd.Dir = work
					cmd.Env = shellTestEnv(t, home)
					cmd.Env = append(cmd.Env, "GOTO_TEST_SHELL="+shell)
					cmd.Env = append(cmd.Env, "GOTO_TEST_RESULT="+resultPath)
					var stderr strings.Builder
					cmd.Stderr = &stderr
					stdout, err := cmd.Output()
					if err != nil {
						if _, ok := err.(*exec.ExitError); !ok {
							t.Fatal(err)
						}
					}
					if got := cmd.ProcessState.ExitCode(); got != tt.exitCode {
						t.Errorf("exit = %d, want %d; stderr: %s", got, tt.exitCode, stderr.String())
					}
					wantStdout := tt.stdout
					if wantStdout == "destination" {
						wantStdout = destination + "\n"
					}
					if string(stdout) != wantStdout {
						t.Errorf("stdout = %q, want %q", stdout, wantStdout)
					}
					if tt.stderr == "" && stderr.Len() != 0 || !strings.Contains(stderr.String(), tt.stderr) {
						t.Errorf("stderr = %q, want %q", stderr.String(), tt.stderr)
					}
					cwd, err := os.ReadFile(resultPath)
					if err != nil {
						t.Fatal(err)
					}
					wantDir := work
					if tt.navigate {
						wantDir = destination
					}
					if string(cwd) != wantDir+"\n" {
						t.Errorf("directory = %q, want %q", cwd, wantDir)
					}
				})
			}
		})
	}
}
