package suggestion

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/similarity"
)

const crossoverCutoff = 0.30

// Sample more closely where the fastest path changed on the initial run.
func crossoverSizes(extra ...int) []int {
	sizes := []int{
		1, 5, 10, 20, 30, 40, 50, 75, 100, 125, 150, 175, 200,
		250, 500, 1000, 2000, 5000, 10000,
	}
	sizes = append(sizes, extra...)
	slices.Sort(sizes)
	return sizes
}

var crossoverFixtures = []struct {
	name  string
	build func(int) marker.MarkerMap
	sizes []int
}{
	{"Diverse", diverseMarkers, crossoverSizes(55, 60, 65, 70, 600, 700, 750, 800, 850, 900)},
	{"Mixed", mixedMarkers, crossoverSizes(55, 60, 65, 70, 80, 85, 130, 135, 140, 145)},
	{"Dense", benchmarkMarkers, crossoverSizes(65, 70, 80, 85, 90, 95)},
}

// Keep one near match and vary the other names without a shared numeric prefix.
func diverseMarkers(size int) marker.MarkerMap {
	stems := []string{
		"music", "billing", "linux", "build", "assets", "games", "inbox",
		"notes", "images", "data", "archive", "videos", "backup", "sandbox",
		"shell", "wiki", "admin", "logs", "fonts", "drafts",
	}
	markers := benchmarkMarkers(1)
	for i := 1; i < size; i++ {
		// An odd stride cycles through distinct 16-bit suffixes.
		name := fmt.Sprintf("%s-%04x", stems[(i-1)%len(stems)], (i*40503)&0xffff)
		markers[name] = marker.Marker{Name: name, Path: filepath.Join("workspace", name)}
	}
	return markers
}

// BenchmarkSuggestionCrossover times one lookup, including worker startup and
// per-worker distance engines. Input construction and file I/O are excluded.
func BenchmarkSuggestionCrossover(b *testing.B) {
	for _, fixture := range crossoverFixtures {
		for _, size := range fixture.sizes {
			b.Run(fmt.Sprintf("%s/markers_%d", fixture.name, size), func(b *testing.B) {
				markers := fixture.build(size)
				b.Run("Sequential", func(b *testing.B) {
					benchmarkSequential(b, markers, similarity.DamerauLevenshtein)
				})
				b.Run("SequentialFiltered", func(b *testing.B) {
					var count int
					b.ReportAllocs()
					for b.Loop() {
						_, count = suggestStreaming(benchmarkTarget, markers, crossoverCutoff)
					}
					b.ReportMetric(float64(count), "candidates/op")
				})
				b.Run("Parallel", func(b *testing.B) {
					benchmarkParallel(b, markers, similarity.ThreadSafeDS)
				})
				b.Run("ParallelFiltered", func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						_ = suggestStreamingParallel(benchmarkTarget, markers, crossoverCutoff, defaultWorkers)
					}
				})
			})
		}
	}
}

func TestSuggestionCrossoverResults(t *testing.T) {
	for _, fixture := range crossoverFixtures {
		for _, size := range fixture.sizes {
			t.Run(fmt.Sprintf("%s/markers_%d", fixture.name, size), func(t *testing.T) {
				markers := fixture.build(size)
				if len(markers) != size {
					t.Fatalf("got %d markers, want %d", len(markers), size)
				}
				want := Suggest(benchmarkTarget, markers, similarity.DamerauLevenshtein)
				filtered, _ := suggestStreaming(benchmarkTarget, markers, crossoverCutoff)
				for name, got := range map[string][]marker.Marker{
					"SequentialFiltered": filtered,
					"Parallel":           SuggestParallel(benchmarkTarget, markers, similarity.ThreadSafeDS),
					"ParallelFiltered":   suggestStreamingParallel(benchmarkTarget, markers, crossoverCutoff, defaultWorkers),
				} {
					if !slices.Equal(got, want) {
						t.Errorf("%s returned %v, want %v", name, got, want)
					}
				}
			})
		}
	}
}
