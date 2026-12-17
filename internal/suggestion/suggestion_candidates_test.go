package suggestion

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/similarity"
)

// Test the proposed threshold without using the fixture's known candidate count.
const candidateThreshold = 80

func suggestByCandidateCount(target string, markers marker.MarkerMap) []marker.Marker {
	var candidates []ScoredMarker
	for key, entry := range markers {
		if passesFilter(target, key, entry.Path, crossoverCutoff) {
			candidates = append(candidates, ScoredMarker{Marker: entry})
		}
	}

	// Reuse the candidate buffer for scores, including on the parallel path.
	if len(candidates) < candidateThreshold {
		ranks := candidates[:0]
		for _, candidate := range candidates {
			ranks = appendLevenshtein(ranks, target, candidate.Marker)
		}
		candidates = ranks
	} else {
		var wg sync.WaitGroup
		for i := range defaultWorkers {
			score := similarity.ThreadSafeDS()
			wg.Go(func() {
				start := i * len(candidates) / defaultWorkers
				end := (i + 1) * len(candidates) / defaultWorkers
				for pos := start; pos < end; pos++ {
					entry := &candidates[pos]
					entry.Score = math.Max(score(target, entry.Name), score(target, filepath.Base(entry.Path)))
				}
			})
		}
		wg.Wait()
	}
	sortSuggestions(candidates)
	results, _ := topK(5, candidates)
	return results
}

// Hold the exact passing names constant as unrelated markers are added.
// The two prefixes in each pair have equal length. Both fields use the same name.
func candidateFixture(total, passing, width int) (string, marker.MarkerMap) {
	target, match, miss := benchmarkTarget, "project-", "sandbox-"
	switch width {
	case 6:
		target, match, miss = "pa0000", "ap", "zz"
	case 24:
		target = strings.Repeat(benchmarkTarget, 2)
		match, miss = "project-0000project-", "sandbox-9999sandbox-"
	}
	markers := make(marker.MarkerMap, total)
	for i := range total {
		prefix := miss
		if i < passing {
			prefix = match
		}
		name := fmt.Sprintf("%s%04d", prefix, i)
		markers[name] = marker.Marker{Name: name, Path: filepath.Join("workspace", name)}
	}
	return target, markers
}

func candidateCases(run func(width, total, passing int)) {
	for _, total := range []int{128, 512, 1000, 2000, 5000, 10000} {
		for _, passing := range []int{0, 16, 32, 48, 56, 64, 72, 80, 88, 96, 112, 128} {
			run(12, total, passing)
		}
	}
	for _, passing := range []int{0, 32, 64, 80, 96, 128, 160, 192, 256, 320, 384, 448, 512} {
		run(6, 512, passing)
	}
	for _, passing := range []int{0, 8, 16, 24, 32, 48, 64, 80, 96, 128} {
		run(24, 512, passing)
	}
}

func BenchmarkCandidateCount(b *testing.B) {
	candidateCases(func(width, total, passing int) {
		b.Run(fmt.Sprintf("length_%d/markers_%d/pass_%d", width, total, passing), func(b *testing.B) {
			target, markers := candidateFixture(total, passing, width)
			b.Run("Sequential", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					_, _ = suggestStreaming(target, markers, crossoverCutoff)
				}
			})
			b.Run("Parallel", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					_ = suggestStreamingParallel(target, markers, crossoverCutoff, defaultWorkers)
				}
			})
			b.Run("CountFirst", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					_ = suggestByCandidateCount(target, markers)
				}
			})
		})
	})
}

func TestCandidateCount(t *testing.T) {
	candidateCases(func(width, total, passing int) {
		t.Run(fmt.Sprintf("length_%d/markers_%d/pass_%d", width, total, passing), func(t *testing.T) {
			target, markers := candidateFixture(total, passing, width)
			want, count := suggestStreaming(target, markers, crossoverCutoff)
			if len(markers) != total || count != passing {
				t.Fatalf("got %d/%d candidates, want %d/%d", count, len(markers), passing, total)
			}
			if got := suggestStreamingParallel(target, markers, crossoverCutoff, defaultWorkers); !slices.Equal(got, want) {
				t.Errorf("parallel: got %v, want %v", got, want)
			}
			if got := suggestByCandidateCount(target, markers); !slices.Equal(got, want) {
				t.Errorf("count first: got %v, want %v", got, want)
			}
		})
	})
}
