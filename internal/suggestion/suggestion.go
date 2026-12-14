package suggestion

import (
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/similarity"
)

var wg sync.WaitGroup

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

func pathDest(path string) string {
	d := strings.Split(path, "/")
	return strings.Split(path, "/")[len(d)-1]
}

func parallelSuggestions(target string, others marker.MarkerMap, simEngineFactory similarity.AlgoFactory) []ScoredMarker {
	size := len(others)
	markers := make([]marker.Marker, 0, size)
	scoredMarkers := make([]ScoredMarker, size)

	for _, m := range others {
		markers = append(markers, m)
	}

	for i := 0; i < 8; i++ {
		simEngine := simEngineFactory()
		wg.Go(func() {
			pos := i * size / 8
			stop := (i + 1) * size / 8

			for ; pos < stop; pos++ {
				keySim := simEngine(target, markers[pos].Name)
				pathSim := simEngine(target, pathDest(markers[pos].Path))
				sim := math.Max(keySim, pathSim)
				scoredMarkers[pos] = ScoredMarker{markers[pos], sim}
			}

		})
	}
	wg.Wait()

	sortSuggestions(scoredMarkers)
	return scoredMarkers
}

func weightedSuggestions(target string, others marker.MarkerMap, simEngine similarity.Algo) []ScoredMarker {
	var comparisons []ScoredMarker
	for key, marker := range others {
		if key == target {
			continue
		}
		keySim := simEngine(target, key)
		pathSim := simEngine(target, pathDest(marker.Path))
		sim := math.Max(keySim, pathSim)

		if sim >= 0.45 {
			comparisons = append(comparisons, ScoredMarker{marker, sim})
		}
	}

	sortSuggestions(comparisons)
	return comparisons
}

func xNearest(max int, ranks []ScoredMarker) ([]marker.Marker, int) {
	var count int
	var best []marker.Marker
	for count = 0; count < max && count < len(ranks); count++ {
		if ranks[count].Score < 0.45 {
			continue
		}
		best = append(best, ranks[count].Marker)
	}

	return best, count
}

func Suggest(target string, markers marker.MarkerMap, simEngine similarity.Algo) []marker.Marker {
	ranks := weightedSuggestions(target, markers, simEngine)
	suggestions, _ := xNearest(5, ranks)
	return suggestions
}

func SuggestParallel(target string, markers marker.MarkerMap, simEngineFactory similarity.AlgoFactory) []marker.Marker {
	ranks := parallelSuggestions(target, markers, simEngineFactory)
	suggestions, _ := xNearest(5, ranks)
	return suggestions
}
