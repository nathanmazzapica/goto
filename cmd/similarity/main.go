package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/nathanmazzapica/goto/internal/similarity"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: similarity <word> <filename>")
		os.Exit(1)
	}

	file, err := os.Open(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	jaccard, damerau, err := closestWords(os.Args[1], file)
	file.Close()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Jaccard: %s\nDamerau-Levenshtein: %s\n", jaccard, damerau)
}

func closestWords(target string, input io.Reader) (string, string, error) {
	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanWords)
	var jaccardWord, damerauWord string
	bestJaccard, bestDamerau := -1.0, -1.0
	for scanner.Scan() {
		word := scanner.Text()
		if score := similarity.Jaccard(target, word); score > bestJaccard {
			jaccardWord, bestJaccard = word, score
		}
		if score := similarity.DamerauLevenshtein(target, word); score > bestDamerau {
			damerauWord, bestDamerau = word, score
		}
		if bestJaccard == 1 && bestDamerau == 1 {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return "", "", fmt.Errorf("reading words: %w", err)
	}
	if jaccardWord == "" {
		return "", "", fmt.Errorf("file contains no words")
	}
	return jaccardWord, damerauWord, nil
}
