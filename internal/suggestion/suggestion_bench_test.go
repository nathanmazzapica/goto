package suggestion

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/similarity"
)

func BenchmarkSuggest(b *testing.B) {
	algorithms := []struct {
		name string
		algo similarity.Algo
	}{
		{"Jaccard", similarity.Jaccard},
		{"DamerauLevenshtein", similarity.DamerauLevenshtein},
	}

	for _, algorithm := range algorithms {
		for _, size := range []int{10, 100, 1000, 10000} {
			b.Run(fmt.Sprintf("%s/markers_%d", algorithm.name, size), func(b *testing.B) {
				markers := make(marker.MarkerMap, size)
				for i := 0; i < size; i++ {
					name := fmt.Sprintf("project-%04d", i)
					markers[name] = marker.Marker{
						Name: name,
						Path: filepath.Join("workspace", "projects", name),
					}
				}

				b.ReportAllocs()
				for b.Loop() {
					_ = Suggest("proejct-0000", markers, algorithm.algo)
				}
			})
		}
	}
}

func BenchmarkParallelLevenShtein(b *testing.B) {
	for _, size := range []int{10, 100, 1000, 10000} {
		b.Run(fmt.Sprintf("markers_%d", size), func(b *testing.B) {
			markers := make(marker.MarkerMap, size)
			for i := 0; i < size; i++ {
				name := fmt.Sprintf("project-%04d", i)
				markers[name] = marker.Marker{
					Name: name,
					Path: filepath.Join("workspace", "projects", name),
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				_ = SuggestParallel("proejct-0000", markers, similarity.ThreadSafeDS)
			}
		})
	}
}
func BenchmarkParallelJaccardBS(b *testing.B) {
	for _, size := range []int{10, 100, 1000, 10000} {
		b.Run(fmt.Sprintf("markers_%d", size), func(b *testing.B) {
			markers := make(marker.MarkerMap, size)
			for i := 0; i < size; i++ {
				name := fmt.Sprintf("project-%04d", i)
				markers[name] = marker.Marker{
					Name: name,
					Path: filepath.Join("workspace", "projects", name),
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				_ = SuggestParallel("proejct-0000", markers, similarity.ThreadSafeJaccardBS)
			}
		})
	}
}
func BenchmarkParallelJaccard(b *testing.B) {
	for _, size := range []int{10, 100, 1000, 10000} {
		b.Run(fmt.Sprintf("markers_%d", size), func(b *testing.B) {
			markers := make(marker.MarkerMap, size)
			for i := 0; i < size; i++ {
				name := fmt.Sprintf("project-%04d", i)
				markers[name] = marker.Marker{
					Name: name,
					Path: filepath.Join("workspace", "projects", name),
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				_ = SuggestParallel("proejct-0000", markers, similarity.ThreadSafeJaccard)
			}
		})
	}
}
