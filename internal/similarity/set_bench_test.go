package similarity

import (
	"testing"
)

func BenchmarkStringUnion(b *testing.B) {
	for b.Loop() {
		stringUnion("abcefhdjdaskdasd", "abd2i4u1klklkjg")
	}
}

func BenchmarkStringToRuneUnion(b *testing.B) {
	a := runeSetFromString("abcefhdjdaskdasd")
	c := runeSetFromString("abd2i4u1klklkjg")
	for b.Loop() {
		setUnion(a, c)
	}
}

func BenchmarkRuneSetIntersection(b *testing.B) {
	a := runeSetFromString("abcefhdjdaskdas")
	for b.Loop() {
		b := runeSetFromString("abd2i4u1klklkjg")
		setIntersection(a, b)
	}
}

func BenchmarkBitSet128Union(b *testing.B) {
	a, _ := BitSetFromString("abcefhdjdaskdasd")
	c, _ := BitSetFromString("abd2i4u1klklkjg")
	for b.Loop() {
		Union(a, c)
	}

}
