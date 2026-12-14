package similarity

import "testing"

func TestBitSetFromStringASCIIBoundary(t *testing.T) {
	set, ok := BitSetFromString("\x00\x7f")
	if !ok || !set.Has(0) || !set.Has(127) {
		t.Fatal("expected both ASCII boundary values in the bitset")
	}
	if _, ok := BitSetFromString("a\x80"); ok {
		t.Fatal("accepted a non-ASCII byte")
	}
}

func TestJaccardBitSetMatchesJaccard(t *testing.T) {
	for _, test := range []struct{ left, right string }{
		{"work", "word"},
		{"café", "cafe"},
		{"cafe", "café"},
		{"東京", "京都"},
		{"🐱", "🐶"},
		{"", "é"},
		{"", ""},
	} {
		got := JaccardBitSet(test.left, test.right)
		if want := Jaccard(test.left, test.right); got != want {
			t.Errorf("JaccardBitSet(%q, %q) = %v, want %v", test.left, test.right, got, want)
		}
	}
}
