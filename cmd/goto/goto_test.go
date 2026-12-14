package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/ui"
)

func createTestMarkers(n int) marker.MarkerMap {
	markers := make(marker.MarkerMap, n)
	names := []string{"zulu", "alpha", "mike", "bravo", "yankee", "charlie",
		"xray", "delta", "whiskey", "echo", "victor", "foxtrot", "uniform",
		"golf", "tango", "hotel", "sierra", "india", "romeo", "juliet",
		"quebec", "kilo", "papa", "lima", "oscar", "november"}

	for i := 0; i < n && i < len(names); i++ {
		markers[names[i]] = marker.Marker{Path: "/some/path/" + names[i]}
	}
	return markers
}

func sortKeysAlphaTest(m marker.MarkerMap) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortKeysUsageTest(m marker.MarkerMap) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		left := m[keys[i]]
		right := m[keys[j]]

		if left.Usage == right.Usage {
			return keys[i] < keys[j]
		}
		return left.Usage > right.Usage
	})

	return keys
}

func sortKeys(m marker.MarkerMap) []string {
	return sortKeysAlphaTest(m)
}

func BenchmarkSortKeys(b *testing.B) {
	markers := createTestMarkers(10)
	for i := 0; i < b.N; i++ {
		sortKeys(markers)
	}
}

func BenchmarkIterateUnsorted(b *testing.B) {
	markers := createTestMarkers(10)
	for i := 0; i < b.N; i++ {
		for key := range markers {
			_ = key
			_ = markers[key]
		}
	}
}

func BenchmarkSortKeys_25Markers(b *testing.B) {
	markers := createTestMarkers(25)
	for i := 0; i < b.N; i++ {
		sortKeys(markers)
	}
}

func BenchmarkIterateUnsorted_25Markers(b *testing.B) {
	markers := createTestMarkers(25)
	for i := 0; i < b.N; i++ {
		for key := range markers {
			_ = key
			_ = markers[key]
		}
	}
}

func TestMigrateOldMarkers_OldFileDoesNotExist(t *testing.T) {
	tmpDir := t.TempDir()
	oldPath := filepath.Join(tmpDir, ".markers")
	newPath := filepath.Join(tmpDir, "new", ".markers")

	// Create new directory
	if err := os.MkdirAll(filepath.Dir(newPath), 0o700); err != nil {
		t.Fatal(err)
	}

	err := migrateOldMarkers(oldPath, newPath)
	if err != nil {
		t.Fatalf("expected no error when old file doesn't exist, got: %v", err)
	}

	// New file should not be created
	if _, err := os.Stat(newPath); !os.IsNotExist(err) {
		t.Error("new file should not exist when old file doesn't exist")
	}
}

func TestMigrateOldMarkers_OldFileEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	oldPath := filepath.Join(tmpDir, ".markers")
	newPath := filepath.Join(tmpDir, "new", ".markers")

	// Create empty old file
	if err := os.WriteFile(oldPath, []byte{}, 0o600); err != nil {
		t.Fatal(err)
	}

	// Create new directory
	if err := os.MkdirAll(filepath.Dir(newPath), 0o700); err != nil {
		t.Fatal(err)
	}

	err := migrateOldMarkers(oldPath, newPath)
	if err != nil {
		t.Fatalf("expected no error when old file is empty, got: %v", err)
	}

	// New file should not be created
	if _, err := os.Stat(newPath); !os.IsNotExist(err) {
		t.Error("new file should not exist when old file is empty")
	}
}

// TestMigrateOldMarkers_MigratesContent ensures that markers from an old .markers file are properly migrated to the new .markers destination
func TestMigrateOldMarkers_MigratesContent(t *testing.T) {
	tmpDir := t.TempDir()
	oldPath := filepath.Join(tmpDir, ".markers")
	newPath := filepath.Join(tmpDir, "new", ".markers")

	oldContent := "project:/home/user/project\nwork:/home/user/work"
	if err := os.WriteFile(oldPath, []byte(oldContent), 0o600); err != nil {
		t.Fatal(err)
	}

	// Create new directory
	if err := os.MkdirAll(filepath.Dir(newPath), 0o700); err != nil {
		t.Fatal(err)
	}

	err := migrateOldMarkers(oldPath, newPath)
	if err != nil {
		t.Fatalf("expected migration to succeed, got: %v", err)
	}

	// Verify content was copied
	newData, err := os.ReadFile(newPath)
	if err != nil {
		t.Fatalf("failed to read new file: %v", err)
	}

	if string(newData) != oldContent {
		t.Errorf("expected new file to have content %q, got %q", oldContent, string(newData))
	}
}

func TestMigrateOldMarkers_DoesNotOverwriteExisting(t *testing.T) {
	tmpDir := t.TempDir()
	oldPath := filepath.Join(tmpDir, ".markers")
	newPath := filepath.Join(tmpDir, "new", ".markers")

	oldContent := "old:marker:/old/path"
	newContent := "new:marker:/new/path"

	if err := os.WriteFile(oldPath, []byte(oldContent), 0o600); err != nil {
		t.Fatal(err)
	}

	// Create new directory and file with content
	if err := os.MkdirAll(filepath.Dir(newPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newPath, []byte(newContent), 0o600); err != nil {
		t.Fatal(err)
	}

	err := migrateOldMarkers(oldPath, newPath)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Verify existing content was preserved
	data, err := os.ReadFile(newPath)
	if err != nil {
		t.Fatalf("failed to read new file: %v", err)
	}

	if string(data) != newContent {
		t.Errorf("expected existing content %q to be preserved, got %q", newContent, string(data))
	}
}

func TestMigrateOldMarkers_MigratesWhenNewFileEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	oldPath := filepath.Join(tmpDir, ".markers")
	newPath := filepath.Join(tmpDir, "new", ".markers")

	oldContent := "project:/home/user/project"

	if err := os.WriteFile(oldPath, []byte(oldContent), 0o600); err != nil {
		t.Fatal(err)
	}

	// Create new directory and empty file
	if err := os.MkdirAll(filepath.Dir(newPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newPath, []byte{}, 0o600); err != nil {
		t.Fatal(err)
	}

	err := migrateOldMarkers(oldPath, newPath)
	if err != nil {
		t.Fatalf("expected migration to succeed, got: %v", err)
	}

	// Verify content was migrated
	data, err := os.ReadFile(newPath)
	if err != nil {
		t.Fatalf("failed to read new file: %v", err)
	}

	if string(data) != oldContent {
		t.Errorf("expected content %q, got %q", oldContent, string(data))
	}
}

func writeMarkers(t *testing.T, home string, markers marker.MarkerMap) {
	t.Helper()
	configDir := filepath.Join(home, ".config", "goto")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatalf("failed to create config dir: %v", err)
	}
	if err := marker.SaveMarkers(markers); err != nil {
		t.Fatalf("failed to save markers: %v", err)
	}
}

func runGoto(t *testing.T, args ...string) string {
	t.Helper()
	var stdout, stderr strings.Builder
	if code := run(args, strings.NewReader(""), &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("goto %q: exit %d, stderr %q", args, code, stderr.String())
	}
	return stdout.String()
}

func TestRunHelpDoesNotLeakFlags(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var stdout, stderr strings.Builder
	code := run([]string{"--names", "--help"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "Usage: goto") {
		t.Fatalf("help: exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	if got := runGoto(t, "--list"); got != "No markers exist! Add one with the -a flag!\n" {
		t.Errorf("unexpected list output after help: %q", got)
	}
}

func TestCheckFlag(t *testing.T) {

	for _, flag := range []string{"--check", "-c"} {
		for _, scenario := range []string{"match", "multiple", "no match", "empty", "previous only", "symlink", "malformed"} {
			t.Run(flag+"/"+scenario, func(t *testing.T) {
				home := t.TempDir()
				dir := filepath.Join(home, "current directory")
				child := filepath.Join(dir, "child")
				if err := os.MkdirAll(child, 0o700); err != nil {
					t.Fatal(err)
				}
				configDir := filepath.Join(home, ".config", "goto")
				if err := os.MkdirAll(configDir, 0o700); err != nil {
					t.Fatal(err)
				}
				data, want := "", ""
				wantExit := 0
				switch scenario {
				case "match":
					data = "my 项目:" + dir + ":7\nprevious:" + home + ":0"
					want = "my 项目\n"
				case "multiple":
					data = "zeta:" + dir + ":99\nalpha:" + dir + ":1\nprevious:" + dir + ":0"
					want = "alpha\nzeta\n"
				case "no match":
					data = "parent:" + home + ":1\nchild:" + child + ":2\nmissing:" + filepath.Join(home, "missing") + ":3"
					wantExit = 1
				case "empty":
					wantExit = 1
				case "previous only":
					data = "previous:" + dir + ":0"
					wantExit = 1
				case "symlink":
					alias := filepath.Join(home, "alias")
					if err := os.Symlink(dir, alias); err != nil {
						t.Skipf("symlink unavailable: %v", err)
					}
					data = "linked:" + alias + ":5"
					want = "linked\n"
				case "malformed":
					data = "broken entry"
					wantExit = 1
				}
				markerPath := filepath.Join(configDir, ".markers")
				if err := os.WriteFile(markerPath, []byte(data), 0o600); err != nil {
					t.Fatal(err)
				}

				t.Setenv("HOME", home)
				t.Chdir(dir)
				var stdout, stderr strings.Builder
				if got := run([]string{flag}, strings.NewReader(""), &stdout, &stderr); got != wantExit {
					t.Fatalf("exit = %d, want %d; stderr: %s", got, wantExit, stderr.String())
				}
				if out := stdout.String(); out != want {
					t.Errorf("stdout = %q, want %q", out, want)
				}
				if scenario == "malformed" {
					if !strings.Contains(stderr.String(), "Error loading markers") {
						t.Errorf("expected load error on stderr, got %q", stderr.String())
					}
				} else if stderr.Len() != 0 {
					t.Errorf("unexpected stderr: %s", stderr.String())
				}
				after, err := os.ReadFile(markerPath)
				if err != nil {
					t.Fatal(err)
				}
				if string(after) != data {
					t.Errorf("check changed marker data: %q", after)
				}
			})
		}
	}
}

func TestNamesFlagPrintsSortedMarkersIncludingSpecials(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	markers := marker.MarkerMap{
		"space name":       {Path: "/path/space name", Usage: 3},
		"marker-with-dash": {Path: "/path/dash", Usage: 3},
		"alpha":            {Path: "/path/alpha", Usage: 1},
		"unicøde":          {Path: "/path/unicøde", Usage: 0},
	}
	writeMarkers(t, home, markers)

	out := runGoto(t, "--names")

	expectedKeys := sortKeysUsageTest(markers)
	expected := strings.Join(expectedKeys, "\n") + "\n"

	if out != expected {
		t.Fatalf("unexpected names output.\nexpected:\n%q\ngot:\n%q", expected, out)
	}
}

func TestNamesFlagHandlesEmptyMarkers(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	writeMarkers(t, home, marker.MarkerMap{})

	out := runGoto(t, "--names")

	if out != "" {
		t.Fatalf("expected no output for empty markers, got %q", out)
	}
}

func TestListOutputsBoxDrawingWithWidths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	markers := marker.MarkerMap{
		"longnameeeee": {Path: "/very/long/path/here"},
		"short":        {Path: "/s"},
		"special name": {Path: "/tmp/special path"},
	}
	writeMarkers(t, home, markers)

	out := runGoto(t, "--list", "--list-format", "box", "--width", "200")

	keys := sortKeysAlphaTest(markers)
	expected := ui.FormatListing(markers, keys, ui.ListingOptions{Format: ui.ListingFormatBox, MaxWidth: 200})

	if out != expected {
		t.Fatalf("unexpected list output.\nexpected:\n%q\ngot:\n%q", expected, out)
	}
}

func TestAddRejectsRecallMarkerName(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	var stdout, stderr strings.Builder
	if code := run([]string{"--add", recallMarkerName}, strings.NewReader(""), &stdout, &stderr); code != 1 || stdout.Len() != 0 {
		t.Fatalf("expected exit 1 and empty stdout, got %d and %q", code, stdout.String())
	}
	out := stderr.String()

	expected := fmt.Sprintf("%s is reserved for tp --recall\n", recallMarkerName)
	if !strings.HasPrefix(out, expected) {
		t.Fatalf("unexpected output when adding reserved marker. expected prefix %q, got %q", expected, out)
	}
}

func TestListSortUsageOrdersByUsage(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	markers := marker.MarkerMap{
		"alpha": {Path: "/path/alpha", Usage: 1},
		"beta":  {Path: "/path/beta", Usage: 3},
		"gamma": {Path: "/path/gamma", Usage: 3},
		"delta": {Path: "/path/delta", Usage: 0},
	}
	writeMarkers(t, home, markers)

	out := runGoto(t, "--list", "--sort", "usage", "--list-format", "box", "--width", "200")

	keys := sortKeysUsageTest(markers)
	expected := ui.FormatListing(markers, keys, ui.ListingOptions{Format: ui.ListingFormatBox, MaxWidth: 200})

	if out != expected {
		t.Fatalf("unexpected usage-sorted list output.\nexpected:\n%q\ngot:\n%q", expected, out)
	}
}

func TestListDefaultsToPlainWhenNotTTY(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	markers := marker.MarkerMap{
		"alpha": {Path: "/path/alpha", Usage: 1},
		"beta":  {Path: "/path/beta", Usage: 2},
	}
	writeMarkers(t, home, markers)

	out := runGoto(t, "--list")

	keys := sortKeysAlphaTest(markers)
	expected := ui.FormatListing(markers, keys, ui.ListingOptions{Format: ui.ListingFormatPlain})
	if out != expected {
		t.Fatalf("unexpected plain list output.\nexpected:\n%q\ngot:\n%q", expected, out)
	}
}

func TestListBoxDropsUsageWhenNarrow(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	markers := marker.MarkerMap{
		"alpha": {Path: "/a/short/path", Usage: 12},
		"beta":  {Path: "/another/short/path", Usage: 4},
	}
	writeMarkers(t, home, markers)

	out := runGoto(t, "--list", "--list-format", "box", "--width", "26")

	if strings.Contains(out, "USAGE") {
		t.Fatalf("expected usage column to be dropped, got output: %q", out)
	}
	if !strings.Contains(out, "┌") {
		t.Fatalf("expected box output, got: %q", out)
	}
}

func TestListBoxTruncatesDestinationKeepsTail(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	longPath := "/very/long/path/to/project"
	markers := marker.MarkerMap{
		"mark": {Path: longPath, Usage: 1},
	}
	writeMarkers(t, home, markers)

	out := runGoto(t, "--list", "--list-format", "box", "--width", "26")

	if strings.Contains(out, longPath) {
		t.Fatalf("expected destination to be truncated, got output: %q", out)
	}
	if !strings.Contains(out, "…") || !strings.Contains(out, "project") {
		t.Fatalf("expected destination tail to be preserved, got output: %q", out)
	}
}

func TestListBoxTruncatesMarkerIfNeeded(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	longName := "veryverylongmarkername"
	markers := marker.MarkerMap{
		longName: {Path: "/short", Usage: 1},
	}
	writeMarkers(t, home, markers)

	out := runGoto(t, "--list", "--list-format", "box", "--width", "22")

	if strings.Contains(out, longName) {
		t.Fatalf("expected marker to be truncated, got output: %q", out)
	}
	if !strings.Contains(out, "veryverylongm…") {
		t.Fatalf("expected marker head to be preserved with ellipsis, got output: %q", out)
	}
}

func TestNavigationIncrementsUsage(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	markers := marker.MarkerMap{
		"alpha": {Path: "/path/alpha", Usage: 2},
	}
	writeMarkers(t, home, markers)

	runGoto(t, "alpha")

	loaded, loadErr := marker.LoadMarkers()
	if loadErr != nil {
		t.Fatalf("failed to reload markers: %v", loadErr)
	}

	if got := loaded["alpha"].Usage; got != 3 {
		t.Fatalf("expected usage to increment to 3, got %d", got)
	}
}

func TestPrintIncrementsUsage(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	markers := marker.MarkerMap{
		"alpha": {Path: "/path/alpha", Usage: 5},
	}
	writeMarkers(t, home, markers)

	out := runGoto(t, "--print", "alpha")

	loaded, loadErr := marker.LoadMarkers()
	if loadErr != nil {
		t.Fatalf("failed to reload markers: %v", loadErr)
	}

	if got := loaded["alpha"].Usage; got != 6 {
		t.Fatalf("expected usage to increment to 6, got %d", got)
	}

	expectedOutput := "/path/alpha\n"
	if out != expectedOutput {
		t.Fatalf("unexpected print output. expected %q got %q", expectedOutput, out)
	}
}
