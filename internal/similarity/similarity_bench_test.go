package similarity

import (
	"fmt"
	"testing"
)

func BenchmarkJaccardSuite(b *testing.B) {
	alphabet := []rune{
		'a', 'b', 'c', 'd', 'e', 'f',
		'g', 'h', 'i', 'j', 'k', 'l',
		'm', 'n', 'o', 'p', 'q', 'r',
		's', 't', 'u', 'v', 'w', 'x',
		'y', 'z', '0', '1', '2', '3',
		'4', '5', '6', '7', '8', '9',
	}

	for length := 1; length < 36; length++ {
		b.Run(fmt.Sprintf("Jaccard-Len%d", length), func(b *testing.B) {
			a := string(alphabet[:length])
			c := string(alphabet[:length])
			for b.Loop() {
				_ = Jaccard(a, c)
			}
		})
	}
}

func BenchmarkJaccardBitSetSuite(b *testing.B) {
	alphabet := []rune{
		'a', 'b', 'c', 'd', 'e', 'f',
		'g', 'h', 'i', 'j', 'k', 'l',
		'm', 'n', 'o', 'p', 'q', 'r',
		's', 't', 'u', 'v', 'w', 'x',
		'y', 'z', '0', '1', '2', '3',
		'4', '5', '6', '7', '8', '9',
	}

	for length := 1; length < 36; length++ {
		a := string(alphabet[:length])
		c := string(alphabet[:length])
		b.Run(fmt.Sprintf("JaccardBS-Len%d", length), func(b *testing.B) {
			for b.Loop() {
				_ = JaccardBitSet(a, c)
			}
		})
	}
}

func BenchmarkDamerauLevenshteinSuite(b *testing.B) {
	alphabet := []rune{
		'a', 'b', 'c', 'd', 'e', 'f',
		'g', 'h', 'i', 'j', 'k', 'l',
		'm', 'n', 'o', 'p', 'q', 'r',
		's', 't', 'u', 'v', 'w', 'x',
		'y', 'z', '0', '1', '2', '3',
		'4', '5', '6', '7', '8', '9',
	}
	for length := 0; length < 36; length++ {
		a := string(alphabet[:length])
		c := string(alphabet[:length])
		b.Run(fmt.Sprintf("DamerauLevenshtein-Len%d", length), func(b *testing.B) {
			for b.Loop() {
				_ = DamerauLevenshtein(a, c)
			}
		})
	}
}

func BenchmarkDamerauLevenshteinIdentical(b *testing.B) {
	for b.Loop() {
		_ = DamerauLevenshtein("abcdefghi", "abcdefghi")
	}
}

func BenchmarkJaccardIdentical(b *testing.B) {
	for b.Loop() {
		_ = Jaccard("abcdefgh", "abcdefgh")
	}
}
