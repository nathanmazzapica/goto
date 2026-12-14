package suggestion

import (
	"slices"
	"testing"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/similarity"
)

func TestSuggestionOrder(t *testing.T) {
	// The first three names contain the same unique characters as "tesst".
	markers := marker.MarkerMap{
		"sets":  {Name: "sets", Usage: 2},
		"test":  {Name: "test", Usage: 2},
		"tests": {Name: "tests", Usage: 5},
		"text":  {Name: "text", Usage: 100},
	}
	want := []string{"tests", "sets", "test", "text"}
	for name, results := range map[string][]marker.Marker{
		"serial":   Suggest("tesst", markers, similarity.Jaccard),
		"parallel": SuggestParallel("tesst", markers, similarity.ThreadSafeJaccardBS),
	} {
		var got []string
		for _, result := range results {
			got = append(got, result.Name)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s suggestions = %v, want %v", name, got, want)
		}
	}
}
