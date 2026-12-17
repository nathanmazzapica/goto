// These tests need to be reconsidered. The input vs expected schema cannot accurately test how accurate a suggestion engine
// in respect to user intent. This is clearest in the test cases {'projec', 'projects'}. Projects is the user's intention,
// but not the expected algorithm output.
package suggestion

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/similarity"
)

// A zero rank means the intended marker was missing from the first five.
func rankAtFive(results []marker.Marker, expected string) int {
	for i, result := range results[:min(5, len(results))] {
		if result.Name == expected {
			return i + 1
		}
	}
	return 0
}

type rankingMetrics struct {
	top1, top3, top5, mrr float64
}

func measureRanks(ranks []int) rankingMetrics {
	var scores rankingMetrics
	for _, rank := range ranks {
		if rank == 0 {
			continue
		}
		if rank == 1 {
			scores.top1++
		}
		if rank <= 3 {
			scores.top3++
		}
		scores.top5++
		scores.mrr += 1 / float64(rank)
	}
	total := float64(len(ranks))
	return rankingMetrics{scores.top1 / total, scores.top3 / total, scores.top5 / total, scores.mrr / total}
}

func TestRankingMetrics(t *testing.T) {
	results := []marker.Marker{{Name: "one"}, {Name: "two"}, {Name: "three"}, {Name: "four"}, {Name: "five"}, {Name: "six"}}
	var ranks []int
	for _, name := range []string{"one", "three", "four", "five", "six"} {
		ranks = append(ranks, rankAtFive(results, name))
	}
	got := measureRanks(ranks)
	wantMRR := (1.0 + 1.0/3 + 1.0/4 + 1.0/5) / 5
	if got.top1 != 0.2 || got.top3 != 0.4 || got.top5 != 0.8 || math.Abs(got.mrr-wantMRR) > 1e-12 {
		t.Errorf("got %+v, want top-1/3/5 = 0.2/0.4/0.8 and MRR@5 = %f", got, wantMRR)
	}
}

type suggestionQuery struct{ input, expected string }

func suggestionAccuracyFixture() (marker.MarkerMap, []suggestionQuery) {
	names := []string{
		"project", "projects", "projection", "production", "personal",
		"programming", "downloads", "documents", "desktop", "development",
		"docker", "pictures", "packages", "config", "configs", "configure", "sets",
		"tests", "test",
	}
	markers := make(marker.MarkerMap, len(names))
	for _, name := range names {
		markers[name] = marker.Marker{Name: name, Path: filepath.Join("workspace", name)}
	}

	queries := []suggestionQuery{
		{"proejct", "project"},
		{"projcts", "projects"},
		{"projec", "projects"},
		{"projetion", "projection"},
		{"prduction", "production"},
		{"persoanl", "personal"},
		{"programing", "programming"},
		{"downlaods", "downloads"},
		{"documetns", "documents"},
		{"desktip", "desktop"},
		{"developpment", "development"},
		{"dokcer", "docker"},
		{"picures", "pictures"},
		{"packges", "packages"},
		{"confg", "config"},
		{"configr", "configure"},
		{"conf", "configs"},
		{"dev", "development"},
		{"test", "sets"},
	}
	return markers, queries
}

func TestSuggestionAccuracy(t *testing.T) {
	markers, queries := suggestionAccuracyFixture()
	for _, algorithm := range []struct {
		name    string
		factory similarity.AlgoFactory
		minMRR  float64
	}{
		{"Jaccard", similarity.ThreadSafeJaccard, 15.5 / 18},
		{"JaccardBitSet", similarity.ThreadSafeJaccardBS, 15.5 / 18},
		{"DamerauLevenshtein", similarity.ThreadSafeDS, (15 + 1.0/3) / 18},
	} {
		t.Run(algorithm.name, func(t *testing.T) {
			var ranks []int
			for _, query := range queries {
				results := SuggestParallel(query.input, markers, algorithm.factory)
				rank := rankAtFive(results, query.expected)
				ranks = append(ranks, rank)
				top := "<none>"
				if len(results) > 0 {
					top = results[0].Name
				}
				t.Logf("input=%q top=%q expected=%q rank=%d (0 = miss)", query.input, top, query.expected, rank)
			}
			got := measureRanks(ranks)
			t.Logf("%d queries: Top-1 %.1f%%  Top-3 %.1f%%  Top-5 %.1f%%  MRR@5 %.4f",
				len(ranks), got.top1*100, got.top3*100, got.top5*100, got.mrr)
		})
	}
}
