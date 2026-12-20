package suggestion

import (
	"math"
	"path/filepath"
	"sort"
	"sync"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/similarity"
)

const defaultWorkers = 8

type ScoredMarker struct {
	marker.Marker
	Score float64
}

func sortSuggestions(ranks []ScoredMarker) {
	sort.Slice(ranks, func(i, j int) bool {
		if ranks[i].Score != ranks[j].Score {
			return ranks[i].Score > ranks[j].Score
		}
		if ranks[i].Usage != ranks[j].Usage {
			return ranks[i].Usage > ranks[j].Usage
		}
		return ranks[i].Name < ranks[j].Name
	})
}

func shouldSkipMarker(key, target string) bool {
	return key == target || key == marker.RecallMarkerName
}

func suggestWithWorkers(target string, others marker.MarkerMap, simEngineFactory similarity.AlgoFactory, workers int) []marker.Marker {
	markers := make([]marker.Marker, 0, len(others))
	for key, m := range others {
		if shouldSkipMarker(key, target) {
			continue
		}
		markers = append(markers, m)
	}
	size := len(markers)
	scoredMarkers := make([]ScoredMarker, size)

	var wg sync.WaitGroup
	for i := range workers {
		simEngine := simEngineFactory()
		wg.Go(func() {
			pos := i * size / workers
			stop := (i + 1) * size / workers

			for ; pos < stop; pos++ {
				keySim := simEngine(target, markers[pos].Name)
				pathSim := simEngine(target, filepath.Base(markers[pos].Path))
				sim := math.Max(keySim, pathSim)
				scoredMarkers[pos] = ScoredMarker{markers[pos], sim}
			}
		})
	}
	wg.Wait()

	sortSuggestions(scoredMarkers)
	suggestions, _ := topK(5, scoredMarkers)
	return suggestions
}

func weightedSuggestions(target string, others marker.MarkerMap, simEngine similarity.Algo) []ScoredMarker {
	var comparisons []ScoredMarker
	for key, entry := range others {
		if shouldSkipMarker(key, target) {
			continue
		}
		keySim := simEngine(target, key)
		pathSim := simEngine(target, filepath.Base(entry.Path))
		sim := math.Max(keySim, pathSim)

		if sim >= 0.45 {
			comparisons = append(comparisons, ScoredMarker{entry, sim})
		}
	}

	sortSuggestions(comparisons)
	return comparisons
}

func topK(k int, ranks []ScoredMarker) ([]marker.Marker, int) {
	var count int
	var best []marker.Marker
	for count = 0; count < k && count < len(ranks); count++ {
		if ranks[count].Score < 0.45 {
			break
		}
		best = append(best, ranks[count].Marker)
	}

	return best, count
}

func Suggest(target string, markers marker.MarkerMap, simEngine similarity.Algo) []marker.Marker {
	ranks := weightedSuggestions(target, markers, simEngine)
	suggestions, _ := topK(5, ranks)
	return suggestions
}

func SuggestParallel(target string, markers marker.MarkerMap, simEngineFactory similarity.AlgoFactory) []marker.Marker {
	return suggestWithWorkers(target, markers, simEngineFactory, defaultWorkers)
}
