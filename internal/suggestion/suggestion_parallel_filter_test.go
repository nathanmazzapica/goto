package suggestion

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/similarity"
)

// Match suggestWithWorkers' partitioning, per-worker scorers and output buffer.
// Each worker scores passing markers immediately, without a candidate list.
func suggestStreamingParallel(target string, markers marker.MarkerMap, cutoff float64, workers int) []marker.Marker {
	entries := make([]marker.Marker, 0, len(markers))
	for _, entry := range markers {
		entries = append(entries, entry)
	}
	ranks := make([]ScoredMarker, len(entries))
	var wg sync.WaitGroup
	for i := range workers {
		score := similarity.ThreadSafeDS()
		wg.Go(func() {
			start := i * len(entries) / workers
			end := (i + 1) * len(entries) / workers
			for pos := start; pos < end; pos++ {
				entry := entries[pos]
				if !passesFilter(target, entry.Name, entry.Path, cutoff) {
					continue
				}
				nameScore := score(target, entry.Name)
				pathScore := score(target, filepath.Base(entry.Path))
				ranks[pos] = ScoredMarker{entry, math.Max(nameScore, pathScore)}
			}
		})
	}
	wg.Wait()

	// Skipped slots have score zero, below the topK threshold.
	sortSuggestions(ranks)
	results, _ := topK(5, ranks)
	return results
}

func BenchmarkStreamingWorkers(b *testing.B) {
	for _, fixture := range filterFixtures {
		for _, size := range filterSizes {
			b.Run(fmt.Sprintf("%s/markers_%d", fixture.name, size), func(b *testing.B) {
				markers := fixture.build(size)
				for _, cutoff := range filterCutoffs {
					b.Run(fmt.Sprintf("Sequential/stream_%.2f", cutoff), func(b *testing.B) {
						b.ReportAllocs()
						for b.Loop() {
							_, _ = suggestStreaming(benchmarkTarget, markers, cutoff)
						}
					})
				}
				for _, workers := range workerCounts {
					b.Run(fmt.Sprintf("workers_%d", workers), func(b *testing.B) {
						b.Run("Direct", func(b *testing.B) {
							b.ReportAllocs()
							for b.Loop() {
								_ = suggestWithWorkers(benchmarkTarget, markers, similarity.ThreadSafeDS, workers)
							}
						})
						for _, cutoff := range filterCutoffs {
							b.Run(fmt.Sprintf("stream_%.2f", cutoff), func(b *testing.B) {
								b.ReportAllocs()
								for b.Loop() {
									_ = suggestStreamingParallel(benchmarkTarget, markers, cutoff, workers)
								}
							})
						}
					})
				}
			})
		}
	}
}

func checkStreamingWorkers(t *testing.T, query string, markers marker.MarkerMap) {
	t.Helper()
	for _, cutoff := range filterCutoffs {
		want, _ := suggestStreaming(query, markers, cutoff)
		for _, workers := range workerCounts {
			got := suggestStreamingParallel(query, markers, cutoff, workers)
			if !slices.Equal(got, want) {
				t.Errorf("query %q, cutoff %.2f, %d workers: got %v, want %v", query, cutoff, workers, got, want)
			}
		}
	}
}

func TestStreamingWorkers(t *testing.T) {
	for _, fixture := range filterFixtures {
		for _, size := range filterSizes {
			t.Run(fmt.Sprintf("%s/markers_%d", fixture.name, size), func(t *testing.T) {
				checkStreamingWorkers(t, benchmarkTarget, fixture.build(size))
			})
		}
	}
	markers, samples := suggestionAccuracyFixture()
	for _, sample := range samples {
		checkStreamingWorkers(t, sample.input, markers)
	}
}
