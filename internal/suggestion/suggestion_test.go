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

func TestSuggestionsExcludeTargetAndRecallMarkers(t *testing.T) {
	tests := []struct {
		name, query string
		markers     marker.MarkerMap
		want        []string
	}{
		{
			name:  "name match",
			query: "previou",
			markers: marker.MarkerMap{
				"previous": {Name: "previous", Path: "/unrelated"},
				"preview":  {Name: "preview", Path: "/preview"},
			},
			want: []string{"preview"},
		},
		{
			name:  "path match does not consume top five slots",
			query: "project",
			markers: marker.MarkerMap{
				"previous": {Name: "previous", Path: "/project", Usage: 10},
				"alpha":    {Name: "alpha", Path: "/project"},
				"beta":     {Name: "beta", Path: "/project"},
				"delta":    {Name: "delta", Path: "/project"},
				"gamma":    {Name: "gamma", Path: "/project"},
				"zeta":     {Name: "zeta", Path: "/project"},
			},
			want: []string{"alpha", "beta", "delta", "gamma", "zeta"},
		},
		{
			name:  "existing target and recall marker",
			query: "project",
			markers: marker.MarkerMap{
				"project":  {Name: "project", Path: "/project", Usage: 20},
				"previous": {Name: "previous", Path: "/project", Usage: 10},
				"alpha":    {Name: "alpha", Path: "/project"},
			},
			want: []string{"alpha"},
		},
		{
			name:  "only target and recall markers",
			query: "project",
			markers: marker.MarkerMap{
				"project":  {Name: "project", Path: "/project"},
				"previous": {Name: "previous", Path: "/project"},
			},
		},
		{
			name:  "only recall marker",
			query: "project",
			markers: marker.MarkerMap{
				"previous": {Name: "previous", Path: "/project"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for name, results := range map[string][]marker.Marker{
				"serial":   Suggest(tt.query, tt.markers, similarity.DamerauLevenshtein),
				"parallel": SuggestParallel(tt.query, tt.markers, similarity.ThreadSafeDS),
			} {
				var got []string
				for _, result := range results {
					got = append(got, result.Name)
				}
				if !slices.Equal(got, tt.want) {
					t.Errorf("%s suggestions = %v, want %v", name, got, tt.want)
				}
			}
			if _, ok := tt.markers["previous"]; !ok {
				t.Error("suggestions removed the recall marker from the marker map")
			}
		})
	}
}
