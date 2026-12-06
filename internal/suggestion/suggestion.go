package suggestion

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/nathanmazzapica/goto/internal/marker"
)

const threshold = 0.6

type ScoredMarker struct {
	marker.Marker
	Score float64
}

func jaccardSimilarity(a, b runeSet) float64 {
	var sim float64
	intersection := setIntersection(a, b)
	union := setUnion(a, b)
	sim = float64(setCardinality(intersection)) / float64(setCardinality(union))
	return sim
}

func weightedSuggestions(target string, others marker.MarkerMap) []ScoredMarker {
	setA := runeSetFromString(target)
	var comparisons []ScoredMarker

	for key, marker := range others {
		if key == target {
			continue
		}
		setOtherKey := runeSetFromString(key)
		dest := strings.Split(marker.Path, "/")
		pathName := dest[len(dest)-1]
		setOtherPath := runeSetFromString(pathName)
		keySim := jaccardSimilarity(setA, setOtherKey)
		pathSim := jaccardSimilarity(setA, setOtherPath)
		sim := math.Max(keySim, pathSim)

		comparisons = append(comparisons, ScoredMarker{marker, sim})
	}

	sort.Slice(comparisons, func(i, j int) bool {
		return comparisons[i].Score > comparisons[j].Score
	})

	return comparisons
}

func xNearest(max int, ranks []ScoredMarker) ([]marker.Marker, int) {
	var count int
	var best []marker.Marker
	for count = 0; count < max && count < len(ranks); count++ {
		best = append(best, ranks[count].Marker)
	}

	return best, count
}

func Suggest(target string, markers marker.MarkerMap) []marker.Marker {
	ranks := weightedSuggestions(target, markers)
	suggestions, _ := xNearest(5, ranks)
	for i := range ranks {
		fmt.Println(ranks[i])
	}
	return suggestions
}
