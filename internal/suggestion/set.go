package suggestion

// A very basic rune set implementation. Authentic handwritten artisan old fashioned vintage code
type runeSet map[rune]struct{}

func setUnion(a, b runeSet) runeSet {
	res := make(runeSet)
	for k := range a {
		res[k] = struct{}{}
	}
	for k := range b {
		res[k] = struct{}{}
	}
	return res
}

func setIntersection(a, b runeSet) runeSet {
	res := make(runeSet)
	for k := range a {
		if _, ok := b[k]; ok {
			res[k] = struct{}{}
		}
	}
	return res
}

func setCardinality(s runeSet) int {
	return len(s)
}

func runeSetFromString(s string) runeSet {
	var set map[rune]struct{}
	for _, c := range s {
		set[c] = struct{}{}
	}
	return set
}
