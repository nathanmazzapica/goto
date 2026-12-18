package similarity

import tdl "github.com/lmas/Damerau-Levenshtein"

// Algo takes two strings and returns a similarity score in [0,1]
// where 1 is the most similar.
type Algo func(a, b string) float64
type AlgoFactory func() Algo

func jaccardSimilarity(a, b string) float64 {
	var sim float64
	intersection := setIntersection(runeSetFromString(a), runeSetFromString(b))
	union := stringUnion(a, b)
	sim = float64(setCardinality(intersection)) / float64(setCardinality(union))
	return sim
}

func JaccardBitSet(a, b string) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1
	}
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	setA, ok := BitSetFromString(a)
	if !ok {
		return Jaccard(a, b)
	}
	setB, ok := BitSetFromString(b)
	if !ok {
		return Jaccard(a, b)
	}
	union := Union(setA, setB)
	intersection := Intersection(setA, setB)
	sim := float64(intersection.Count()) / float64(union.Count())
	return sim
}

func Jaccard(a, b string) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1
	}
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	return jaccardSimilarity(a, b)
}

func DamerauLevenshtein(a, b string) float64 {
	return damerauSimilarity(a, b, tdl.Distance)
}

func damerauSimilarity(a, b string, distance func(string, string) int) float64 {
	// tdl v1.0.0 grows its square matrix for only the first oversized input.
	// Distance is symmetric, so put the longer string first to cover both.
	if len(a) < len(b) {
		a, b = b, a
	}
	if len(a) == 0 {
		return 1
	}
	if len(b) == 0 {
		return 0
	}
	return 1 - float64(distance(a, b))/float64(len(a))
}

func ThreadSafeDS() Algo {
	engine := tdl.New(100)
	return func(a, b string) float64 {
		return damerauSimilarity(a, b, engine.Distance)
	}
}

func ThreadSafeJaccardBS() Algo {
	return JaccardBitSet
}

func ThreadSafeJaccard() Algo {
	return Jaccard
}
