package main

import (
	"strings"
	"testing"
)

func TestClosestWords(t *testing.T) {
	for _, test := range []struct {
		target, words, wantJaccard, wantDamerau string
	}{
		{"proejct", "home\tproject\nwork", "project", "project"},
		{"cat", "act cat car", "act", "cat"},
		{"cat", "bat hat", "bat", "bat"},
		{"cat", "dog fox", "dog", "dog"},
		{"abcd", "dcba abce", "dcba", "abce"},
	} {
		jaccard, damerau, err := closestWords(test.target, strings.NewReader(test.words))
		if err != nil || jaccard != test.wantJaccard || damerau != test.wantDamerau {
			t.Errorf("closestWords(%q, %q) = %q, %q, %v; want %q, %q", test.target, test.words, jaccard, damerau, err, test.wantJaccard, test.wantDamerau)
		}
	}
}

func TestClosestWordsEmptyFile(t *testing.T) {
	if _, _, err := closestWords("cat", strings.NewReader(" \n\t")); err == nil {
		t.Fatal("expected an error for a file with no words")
	}
}
