package suggestion

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"testing"

	"github.com/nathanmazzapica/goto/internal/marker"
	"github.com/nathanmazzapica/goto/internal/similarity"
)

var filterCutoffs = []float64{0.30, 0.45, 0.65}

func passesFilter(target, key, path string, cutoff float64) bool {
	return key != target && (similarity.JaccardBitSet(target, key) >= cutoff ||
		similarity.JaccardBitSet(target, filepath.Base(path)) >= cutoff)
}

func appendLevenshtein(ranks []ScoredMarker, target string, entry marker.Marker) []ScoredMarker {
	nameScore := similarity.DamerauLevenshtein(target, entry.Name)
	pathScore := similarity.DamerauLevenshtein(target, filepath.Base(entry.Path))
	score := math.Max(nameScore, pathScore)
	if score >= 0.45 {
		return append(ranks, ScoredMarker{entry, score})
	}
	return ranks
}

// suggestFiltered is a sequential experiment. Keep every marker that qualifies
// on either field, then rank only by Damerau-Levenshtein, usage and name.
func suggestFiltered(target string, markers marker.MarkerMap, cutoff float64) ([]marker.Marker, int) {
	var candidates []ScoredMarker
	for key, entry := range markers {
		if passesFilter(target, key, entry.Path, cutoff) {
			candidates = append(candidates, ScoredMarker{Marker: entry})
		}
	}

	// Compact in place to avoid allocating a second result buffer.
	ranks := candidates[:0]
	for _, candidate := range candidates {
		ranks = appendLevenshtein(ranks, target, candidate.Marker)
	}
	sortSuggestions(ranks)
	results, _ := topK(5, ranks)
	return results, len(candidates)
}

// Score candidates as they pass the same filter to isolate the cost of storing them.
func suggestStreaming(target string, markers marker.MarkerMap, cutoff float64) ([]marker.Marker, int) {
	var ranks []ScoredMarker
	var count int
	for key, entry := range markers {
		if passesFilter(target, key, entry.Path, cutoff) {
			count++
			ranks = appendLevenshtein(ranks, target, entry)
		}
	}
	sortSuggestions(ranks)
	results, _ := topK(5, ranks)
	return results, count
}

func mixedMarkers(size int) marker.MarkerMap {
	stems := []string{
		"project", "docker", "reports", "music", "downloads",
		"billing", "website", "photos", "packages", "config",
		"backend", "assets", "client", "scripts", "research",
		"notes", "build", "archive", "tools", "sandbox",
	}
	markers := make(marker.MarkerMap, size)
	for i := range size {
		name := fmt.Sprintf("%s-%04d", stems[i%len(stems)], i)
		markers[name] = marker.Marker{Name: name, Path: filepath.Join("workspace", name)}
	}
	return markers
}

var filterFixtures = []struct {
	name  string
	build func(int) marker.MarkerMap
}{
	{"Mixed", mixedMarkers},
	{"SharedPrefix", benchmarkMarkers},
}

var filterSizes = []int{10, 100, 1000, 10000}

func BenchmarkSuggestFiltered(b *testing.B) {
	for _, fixture := range filterFixtures {
		for _, size := range filterSizes {
			b.Run(fmt.Sprintf("%s/markers_%d", fixture.name, size), func(b *testing.B) {
				markers := fixture.build(size)
				b.Run("Direct", func(b *testing.B) {
					benchmarkSequential(b, markers, similarity.DamerauLevenshtein)
					b.ReportMetric(float64(size), "candidates/op")
				})
				for _, method := range []struct {
					name    string
					suggest func(string, marker.MarkerMap, float64) ([]marker.Marker, int)
				}{
					{"Buffered", suggestFiltered},
					{"Streaming", suggestStreaming},
				} {
					for _, cutoff := range filterCutoffs {
						b.Run(fmt.Sprintf("%s_%.2f", method.name, cutoff), func(b *testing.B) {
							var count int
							b.ReportAllocs()
							for b.Loop() {
								_, count = method.suggest(benchmarkTarget, markers, cutoff)
							}
							b.ReportMetric(float64(count), "candidates/op")
						})
					}
				}
			})
		}
	}
}

func checkFiltered(t *testing.T, query string, markers marker.MarkerMap, cutoff float64) []marker.Marker {
	t.Helper()
	filtered, count := suggestFiltered(query, markers, cutoff)
	streamed, streamedCount := suggestStreaming(query, markers, cutoff)
	if count != streamedCount || !slices.Equal(filtered, streamed) {
		t.Fatalf("query %q, cutoff %.2f: buffered %v (%d candidates), streaming %v (%d candidates)",
			query, cutoff, filtered, count, streamed, streamedCount)
	}
	return filtered
}

func TestSuggestFilteredBenchmarkResults(t *testing.T) {
	for _, fixture := range filterFixtures {
		for _, size := range filterSizes {
			markers := fixture.build(size)
			direct := Suggest(benchmarkTarget, markers, similarity.DamerauLevenshtein)
			for _, cutoff := range filterCutoffs {
				filtered := checkFiltered(t, benchmarkTarget, markers, cutoff)
				want := direct
				// The stricter cutoffs discard the runner-up photos-0007.
				if fixture.name == "Mixed" && size == 10 && cutoff >= 0.45 {
					if len(direct) != 2 || direct[1].Name != "photos-0007" {
						t.Fatalf("unexpected baseline %v", direct)
					}
					want = direct[:1]
				}
				if !slices.Equal(want, filtered) {
					t.Errorf("%s/%d, cutoff %.2f: direct %v, filtered %v", fixture.name, size, cutoff, direct, filtered)
				}
			}
		}
	}
}

func TestSuggestFiltered(t *testing.T) {
	const target = "proejct"
	markers := marker.MarkerMap{
		target:    {Name: target, Path: target},
		"alias":   {Name: "alias", Path: filepath.Join("workspace", "project"), Usage: 2},
		"project": {Name: "project", Path: "other"},
		"other":   {Name: "other", Path: "other"},
	}
	want := Suggest(target, markers, similarity.DamerauLevenshtein)
	for _, cutoff := range filterCutoffs {
		got, count := suggestFiltered(target, markers, cutoff)
		wantCount := 2
		if cutoff <= 0.50 { // "other" passes Jaccard but fails the final edit score.
			wantCount++
		}
		if count != wantCount || !slices.Equal(got, want) {
			t.Errorf("cutoff %.2f: %d candidates, got %v, want %d candidates and %v", cutoff, count, got, wantCount, want)
		}
	}
}

func TestSuggestFilteredMisses(t *testing.T) {
	// Both pairs have edit similarity 0.50. Their Jaccard scores are 1/3 and 1/5.
	for _, test := range []struct {
		query, name string
		cutoff      float64
	}{
		{"gi", "go", 0.45},
		{"book", "door", 0.30},
	} {
		markers := marker.MarkerMap{test.name: {Name: test.name, Path: test.name}}
		direct := Suggest(test.query, markers, similarity.DamerauLevenshtein)
		filtered := checkFiltered(t, test.query, markers, test.cutoff)
		if len(direct) != 1 || len(filtered) != 0 {
			t.Errorf("query %q: direct %v, cutoff %.2f got %v", test.query, direct, test.cutoff, filtered)
		}
	}
}

// Generate distinct, missing queries one edit from the ASCII sample names.
func typoQueries(markers marker.MarkerMap) []string {
	seen := make(map[string]bool)
	var queries []string
	add := func(query string) {
		if _, exists := markers[query]; !exists && !seen[query] {
			seen[query] = true
			queries = append(queries, query)
		}
	}
	for name := range markers {
		for i := range name {
			add(name[:i] + name[i+1:])
			add(name[:i] + "x" + name[i+1:])
			add(name[:i] + "x" + name[i:])
			if i+1 < len(name) {
				add(name[:i] + name[i+1:i+2] + name[i:i+1] + name[i+2:])
			}
		}
		add(name + "x")
	}
	slices.Sort(queries)
	return queries
}

func TestSuggestFilteredAgreement(t *testing.T) {
	markers, examples := suggestionAccuracyFixture()
	var samples []string
	for _, query := range examples {
		samples = append(samples, query.input)
	}
	for _, group := range []struct {
		name    string
		queries []string
	}{
		{"Samples", samples},
		{"Generated", typoQueries(markers)},
	} {
		t.Run(group.name, func(t *testing.T) {
			for _, cutoff := range filterCutoffs {
				var nonempty, sameFirst, sameList, reordered, shortened, replacements int
				for _, query := range group.queries {
					direct := Suggest(query, markers, similarity.DamerauLevenshtein)
					filtered := checkFiltered(t, query, markers, cutoff)
					firstChanged := len(direct) > 0 && (len(filtered) == 0 || filtered[0] != direct[0])
					if len(direct) > 0 {
						nonempty++
						if !firstChanged {
							sameFirst++
						}
					}
					if slices.Equal(direct, filtered) {
						sameList++
						continue
					}
					switch {
					case len(filtered) < len(direct):
						shortened++
						last := -1
						for _, entry := range filtered {
							pos := slices.Index(direct, entry)
							if pos <= last {
								t.Errorf("query %q, cutoff %.2f: %v is not a subsequence of %v", query, cutoff, filtered, direct)
								break
							}
							last = pos
						}
					case slices.ContainsFunc(filtered, func(entry marker.Marker) bool {
						return !slices.Contains(direct, entry)
					}):
						replacements++
					default:
						reordered++
					}
					if cutoff == 0.30 || (cutoff == 0.45 && firstChanged) {
						t.Errorf("query %q, cutoff %.2f: direct %v, filtered %v", query, cutoff, direct, filtered)
					} else if group.name == "Samples" || firstChanged {
						t.Logf("query %q, cutoff %.2f: direct %v, filtered %v", query, cutoff, direct, filtered)
					}
				}
				t.Logf("cutoff %.2f: top result %d/%d, ordered top five %d/%d", cutoff, sameFirst, nonempty, sameList, len(group.queries))
				t.Logf("cutoff %.2f: order only %d, shorter %d, replacements %d", cutoff, reordered, shortened, replacements)
				if reordered != 0 {
					t.Errorf("cutoff %.2f reordered %d lists without changing membership", cutoff, reordered)
				}
			}
		})
	}
}
