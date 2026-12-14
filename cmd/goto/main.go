package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/nathanmazzapica/goto/internal/similarity"
	"github.com/nathanmazzapica/goto/internal/suggestion"
	"golang.org/x/term"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/shell"
	"github.com/nathanmazzapica/goto/internal/ui"
)

var adding bool
var deleting bool
var deleteConfirmed bool
var listing bool
var recall bool

var printing bool
var names bool
var checking bool
var sortOption string
var listFormat string
var listWidth int

const recallMarkerName = "previous"

func setRecall(markers marker.MarkerMap) error {
	curDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get current directory: %w", err)
	}

	existingUsage := 0
	if recallMarker, ok := markers[recallMarkerName]; ok {
		existingUsage = recallMarker.Usage
	}

	markers[recallMarkerName] = marker.Marker{Name: recallMarkerName, Path: curDir, Usage: existingUsage}

	return marker.SaveMarkers(markers)
}

func ensureDotFiles() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	dir := filepath.Join(home, ".config", "goto")
	file := filepath.Join(dir, ".markers")
	oldFile := filepath.Join(home, ".markers")

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	// Check if we need to migrate from old path
	if err := migrateOldMarkers(oldFile, file); err != nil {
		return err
	}

	// #nosec G304 -- filepath is not user-controlled
	f, err := os.OpenFile(file, os.O_CREATE|os.O_RDONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	return nil
}

// migrateOldMarkers copies markers from old path (~/.markers) to new path (~/.config/goto/.markers)
// if the old file exists and the new file is empty or doesn't exist.
func migrateOldMarkers(oldPath, newPath string) error {
	// Check if old file exists
	// #nosec G304 -- oldPath is not user-controlled
	oldData, err := os.ReadFile(oldPath)
	if err != nil {
		// Old file doesn't exist, nothing to migrate
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	// Check if old file has content
	if len(oldData) == 0 {
		return nil
	}

	// Check if new file exists and has content
	// #nosec G304 -- newPath is not user-controlled
	newData, err := os.ReadFile(newPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	// If new file has content, don't overwrite it
	if len(newData) > 0 {
		return nil
	}

	// Migrate: copy old data to new path
	if err := os.WriteFile(newPath, oldData, 0o600); err != nil {
		return err
	}

	return nil
}

func incrementUsage(name string, markers marker.MarkerMap) {
	if name == recallMarkerName {
		return
	}

	if m, ok := markers[name]; ok {
		m.Usage++
		markers[name] = m
	}
}

func sortKeysAlpha(m marker.MarkerMap) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortKeysUsage(m marker.MarkerMap) []string {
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

func main() {
	// Shell startup must work without creating, migrating, or loading markers.
	if len(os.Args) > 1 && (os.Args[1] == "init" || os.Args[1] == "install") {
		if err := runShellCommand(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	err := ensureDotFiles()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error ensuring dotfiles: %v\n", err)
		os.Exit(1)
	}

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "must pass at least one argument")
		os.Exit(1)
	}

	flag.BoolVar(&adding, "add", false, "Adds a new marker with the provided name at the current working directory")
	flag.BoolVar(&adding, "a", false, "Adds a new marker with the provided name at the current working directory")

	flag.BoolVar(&deleting, "delete", false, "Deletes the specified marker.")
	flag.BoolVar(&deleting, "d", false, "Deletes the specified marker")
	flag.BoolVar(&deleteConfirmed, "dC", false, "Deletes the specified marker without confirmation")

	flag.BoolVar(&listing, "list", false, "Lists the available markers")
	flag.BoolVar(&listing, "l", false, "Lists the available markers")

	flag.BoolVar(&recall, "recall", false, "Return to the previous directory")
	flag.BoolVar(&recall, "r", false, "Return to the previous directory")

	flag.BoolVar(&printing, "print", false, "Prints the directory the specified marker points to")
	flag.BoolVar(&printing, "p", false, "Prints the directory the specified marker points to")

	flag.BoolVar(&names, "names", false, "Prints available marker names")
	flag.BoolVar(&names, "n", false, "Prints available marker names")
	flag.BoolVar(&checking, "check", false, "Prints marker names for the current directory")
	flag.BoolVar(&checking, "c", false, "Prints marker names for the current directory")
	flag.StringVar(&sortOption, "sort", "alpha", "Sort order for --list: alpha or usage")
	flag.StringVar(&listFormat, "list-format", "auto", "Format for --list: auto, box, or plain")
	flag.IntVar(&listWidth, "width", 0, "Override terminal width for --list (columns)")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: goto [flags] <marker>")
		fmt.Fprintln(flag.CommandLine.Output(), "       goto init [zsh|bash]     Print shell integration for eval")
		fmt.Fprintln(flag.CommandLine.Output(), "       goto install [zsh|bash]  Print shell setup instructions")
		flag.PrintDefaults()
	}
	flag.Parse()

	markers, err := marker.LoadMarkers()
	if markers == nil {
		markers = make(marker.MarkerMap)
	}

	if err != nil {
		if os.IsNotExist(err) {
			if !names && !adding && !checking {
				fmt.Fprintln(os.Stderr, "No markers exist! Add one with the -a flag!")
				os.Exit(1)
			}
		} else {
			fmt.Fprintf(os.Stderr, "Error loading markers: %v\n", err)
			os.Exit(1)
		}
	}

	if checking {
		dir, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting current directory: %v\n", err)
			os.Exit(1)
		}
		currentInfo, err := os.Stat(dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading current directory: %v\n", err)
			os.Exit(1)
		}
		found := false
		for _, key := range sortKeysAlpha(markers) {
			if key == recallMarkerName {
				continue
			}
			// Compare directory identity so symlink aliases match too.
			info, err := os.Stat(markers[key].Path)
			if err == nil && os.SameFile(currentInfo, info) {
				fmt.Println(key)
				found = true
			}
		}
		if !found {
			os.Exit(1)
		}
		return
	}

	if names {
		sortedKeys := sortKeysUsage(markers)
		for _, key := range sortedKeys {
			fmt.Println(key)
		}
		os.Exit(0)
	}

	target := os.Args[len(os.Args)-1]

	if listing {
		if sortOption != "alpha" && sortOption != "usage" {
			fmt.Fprintf(os.Stderr, "invalid sort option: %s\n", sortOption)
			os.Exit(1)
		}

		if listFormat != "auto" && listFormat != "box" && listFormat != "plain" {
			fmt.Fprintf(os.Stderr, "invalid list format: %s\n", listFormat)
			os.Exit(1)
		}

		if len(markers) == 0 {
			fmt.Println("No markers exist! Add one with the -a flag!")
			os.Exit(0)
		}

		keys := sortKeysAlpha(markers)
		if sortOption == "usage" {
			keys = sortKeysUsage(markers)
		}

		isTTY := term.IsTerminal(int(os.Stdout.Fd()))
		format := ui.ListingFormat(listFormat)
		if listFormat == "auto" {
			if isTTY {
				format = ui.ListingFormatBox
			} else {
				format = ui.ListingFormatPlain
			}
		}

		maxWidth := 0
		if format == ui.ListingFormatBox {
			if listWidth > 0 {
				maxWidth = listWidth
			} else if isTTY {
				if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 {
					maxWidth = w
				} else {
					maxWidth = fallbackWidth()
				}
			} else {
				maxWidth = fallbackWidth()
			}
		}

		fmt.Print(ui.FormatListing(markers, keys, ui.ListingOptions{Format: format, MaxWidth: maxWidth}))
		os.Exit(0)
	}

	if deleting || deleteConfirmed {
		if destination, ok := markers[target]; ok && !deleteConfirmed {
			fmt.Fprintf(os.Stderr, "Are you sure you want to delete %s -> %s [y/N] ", target, destination.Path)
			scanner := bufio.NewScanner(os.Stdin)
			confirmed := false
			if scanner.Scan() {
				answer := strings.TrimSpace(scanner.Text())
				confirmed = strings.EqualFold(answer, "y") || strings.EqualFold(answer, "yes")
			}
			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "Error reading confirmation:", err)
				os.Exit(1)
			}
			if !confirmed {
				fmt.Fprintln(os.Stderr, "Deletion cancelled.")
				return
			}
		}
		err := marker.Delete(target, markers)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error deleting marker:", err)
			os.Exit(1)
		}
		fmt.Printf("Successfully deleted marker <%s>!\n", target)
		os.Exit(0)
	}

	if adding {
		if target == "init" {
			fmt.Fprintln(os.Stderr, "init is reserved for shell initialization")
			os.Exit(1)
		}
		if target == recallMarkerName {
			fmt.Fprintf(os.Stderr, "%s is reserved for tp --recall\n", recallMarkerName)
			os.Exit(1)
		}

		dir, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting current directory: %v\n", err)
			os.Exit(1)
		}
		markers, err := marker.Add(target, dir, markers)

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		err = marker.SaveMarkers(markers)

		if err != nil {
			fmt.Fprintln(os.Stderr, "Error writing markers to file:", err)
			// TODO: Gracefully handle by restoring from a backup
			os.Exit(1)
		}

		fmt.Printf("Added marker <%s> at %s\n", target, dir)
		os.Exit(0)
	}

	if recall {
		if t, ok := markers[recallMarkerName]; ok {
			destDir := t.Path
			err := setRecall(markers)
			if err != nil {
				fmt.Fprintln(os.Stderr, "error updating recall dest:", err)
				os.Exit(1)
			}
			fmt.Println(destDir)
			os.Exit(0)
		}

		fmt.Fprintln(os.Stderr, "No recall position")
		os.Exit(1)
	}

	if t, ok := markers[target]; ok {
		destDir := t.Path
		incrementUsage(target, markers)
		err := setRecall(markers)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error updating recall dest:", err)
			os.Exit(1)
		}
		fmt.Println(destDir)
		os.Exit(0)
	}

	fmt.Fprintf(os.Stderr, "Marker <%s> does not exist!\nUse tp -l to list available markers\n", target)
	suggestions := suggestion.SuggestParallel(target, markers, similarity.ThreadSafeJaccardBS)
	// suggestions := suggestion.Suggest(target, markers, similarity.DamerauLevenshtein)
	for _, suggestion := range suggestions {
		fmt.Fprintf(os.Stderr, "Did you mean %s -> (%s)?\n", suggestion.Name, suggestion.Path)
	}
	os.Exit(1)
}

func runShellCommand(args []string) error {
	if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
		fmt.Printf("Usage: goto %s [zsh|bash]\nOmit the shell to detect it from $SHELL.\n", args[0])
		return nil
	}
	if len(args) > 2 {
		return fmt.Errorf("usage: goto %s [zsh|bash]", args[0])
	}
	name := filepath.Base(os.Getenv("SHELL"))
	if len(args) == 2 {
		name = args[1]
	} else if name == "." {
		return fmt.Errorf("cannot detect shell; run goto %s zsh or goto %s bash", args[0], args[0])
	}
	var output string
	var err error
	if args[0] == "init" {
		output, err = shell.Init(name)
	} else {
		output, err = shell.Install(name)
	}
	if err != nil {
		return err
	}
	fmt.Print(output)
	return nil
}

func fallbackWidth() int {
	if columns := os.Getenv("COLUMNS"); columns != "" {
		if value, err := strconv.Atoi(columns); err == nil && value > 0 {
			return value
		}
	}
	return 80
}
