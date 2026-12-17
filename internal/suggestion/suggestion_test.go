package suggestion

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/similarity"
)

func TestSuggestWorkersMatchSequential(t *testing.T) {
	for _, algorithm := range benchmarkAlgorithms {
		for _, size := range workerBenchmarkSizes {
			t.Run(fmt.Sprintf("%s/markers_%d", algorithm.name, size), func(t *testing.T) {
				markers := benchmarkMarkers(size)
				want := Suggest(benchmarkTarget, markers, algorithm.algo)
				for _, workers := range workerCounts {
					got := suggestWithWorkers(benchmarkTarget, markers, algorithm.factory, workers)
					if !slices.Equal(got, want) {
						t.Errorf("%d workers returned %v, want %v", workers, got, want)
					}
				}
			})
		}
	}
}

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
