package suggestion

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/similarity"
)

const benchmarkTarget = "proejct-0000"

var benchmarkAlgorithms = []struct {
	name    string
	algo    similarity.Algo
	factory similarity.AlgoFactory
}{
	{"Jaccard", similarity.Jaccard, similarity.ThreadSafeJaccard},
	{"JaccardBS", similarity.JaccardBitSet, similarity.ThreadSafeJaccardBS},
	{"DamerauLevenshtein", similarity.DamerauLevenshtein, similarity.ThreadSafeDS},
}

var workerCounts = []int{1, 2, 4, 8, 12, 16}
var workerBenchmarkSizes = []int{10, 100, 1000, 10000}

func benchmarkMarkers(size int) marker.MarkerMap {
	markers := make(marker.MarkerMap, size)
	for i := range size {
		name := fmt.Sprintf("project-%04d", i)
		markers[name] = marker.Marker{
			Name: name,
			Path: filepath.Join("workspace", "projects", name),
		}
	}
	return markers
}

func benchmarkSequential(b *testing.B, markers marker.MarkerMap, algo similarity.Algo) {
	b.ReportAllocs()
	for b.Loop() {
		_ = Suggest(benchmarkTarget, markers, algo)
	}
}

func benchmarkParallel(b *testing.B, markers marker.MarkerMap, factory similarity.AlgoFactory) {
	b.ReportAllocs()
	for b.Loop() {
		_ = SuggestParallel(benchmarkTarget, markers, factory)
	}
}

func BenchmarkSuggestComparison(b *testing.B) {
	for _, algorithm := range benchmarkAlgorithms {
		for _, size := range []int{1, 10, 1000, 10000} {
			b.Run(fmt.Sprintf("%s/markers_%d", algorithm.name, size), func(b *testing.B) {
				markers := benchmarkMarkers(size)
				b.Run("Suggest", func(b *testing.B) {
					benchmarkSequential(b, markers, algorithm.algo)
				})
				b.Run("SuggestParallel", func(b *testing.B) {
					benchmarkParallel(b, markers, algorithm.factory)
				})
			})
		}
	}
}

func BenchmarkSuggestWorkers(b *testing.B) {
	for _, algorithm := range benchmarkAlgorithms {
		for _, size := range workerBenchmarkSizes {
			b.Run(fmt.Sprintf("%s/markers_%d", algorithm.name, size), func(b *testing.B) {
				markers := benchmarkMarkers(size)
				// Even one worker pays for goroutine setup, so time Suggest separately.
				b.Run("Suggest", func(b *testing.B) {
					benchmarkSequential(b, markers, algorithm.algo)
				})
				for _, workers := range workerCounts {
					b.Run(fmt.Sprintf("workers_%d", workers), func(b *testing.B) {
						b.ReportAllocs()
						for b.Loop() {
							_ = suggestWithWorkers(benchmarkTarget, markers, algorithm.factory, workers)
						}
					})
				}
			})
		}
	}
}

func BenchmarkSuggest(b *testing.B) {
	for _, algorithm := range []struct {
		name string
		algo similarity.Algo
	}{
		{"Jaccard", similarity.Jaccard},
		{"DamerauLevenshtein", similarity.DamerauLevenshtein},
	} {
		for _, size := range []int{10, 100, 1000, 10000} {
			b.Run(fmt.Sprintf("%s/markers_%d", algorithm.name, size), func(b *testing.B) {
				benchmarkSequential(b, benchmarkMarkers(size), algorithm.algo)
			})
		}
	}
}

func benchmarkParallelSizes(b *testing.B, factory similarity.AlgoFactory) {
	for _, size := range []int{10, 100, 1000, 10000} {
		b.Run(fmt.Sprintf("markers_%d", size), func(b *testing.B) {
			benchmarkParallel(b, benchmarkMarkers(size), factory)
		})
	}
}

func BenchmarkParallelLevenShtein(b *testing.B) {
	benchmarkParallelSizes(b, similarity.ThreadSafeDS)
}

func BenchmarkParallelJaccardBS(b *testing.B) {
	benchmarkParallelSizes(b, similarity.ThreadSafeJaccardBS)
}

func BenchmarkParallelJaccard(b *testing.B) {
	benchmarkParallelSizes(b, similarity.ThreadSafeJaccard)
}
