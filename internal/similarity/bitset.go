package similarity

import (
	"fmt"
	"math/bits"
	"unicode/utf8"
)

func errInvalidWord(pos uint) error {
	return fmt.Errorf("bitset pos error: %d is out of bounds [0,127]", pos)
}

func bitPos(pos uint) (uint, uint, error) {
	if pos >= 128 {
		return 0, 0, errInvalidWord(pos)
	}
	word := pos / 64
	offset := pos % 64
	return word, offset, nil
}

type BitSet128 [2]uint64

func (b *BitSet128) Set(pos uint) error {
	word, offset, err := bitPos(pos)

	if err != nil {
		return err
	}

	b[word] |= uint64(1) << offset

	return nil
}

func (b BitSet128) Has(pos uint) bool {
	word, offset, err := bitPos(pos)
	if err != nil {
		return false
	}

	return (b[word] & (uint64(1) << offset)) != 0
}

func (b BitSet128) Count() int {
	return bits.OnesCount64(b[1]) + bits.OnesCount64(b[0])
}

func Union(a, b BitSet128) BitSet128 {
	var u BitSet128
	u[0] = a[0] | b[0]
	u[1] = a[1] | b[1]

	return u
}

func Intersection(a, b BitSet128) BitSet128 {
	var u BitSet128
	u[0] = a[0] & b[0]
	u[1] = a[1] & b[1]

	return u
}

// BitSetFromString returns the set of ASCII characters in s, or false if s contains a non-ASCII byte.
func BitSetFromString(s string) (BitSet128, bool) {
	var b BitSet128
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return BitSet128{}, false
		}
		err := b.Set(uint(s[i]))
		if err != nil {
			return BitSet128{}, false
		}
	}
	return b, true
}
