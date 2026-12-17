package similarity

import (
	"strings"
	"testing"
)

func TestDamerauLevenshteinMatrixGrowth(t *testing.T) {
	short := strings.Repeat("x", 100)
	long := strings.Repeat("x", 400)
	for _, test := range []struct {
		name  string
		score Algo
	}{
		{"shared", DamerauLevenshtein},
		{"worker", ThreadSafeDS()},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := test.score(short, long); got != 0.25 {
				t.Errorf("short to long = %v, want 0.25", got)
			}
			if got := test.score(long, short); got != 0.25 {
				t.Errorf("long to short = %v, want 0.25", got)
			}
		})
	}
}
