package similarity

import (
	"fmt"
	"math/bits"
)

func errInvalidWord(word uint) error {
	return fmt.Errorf("bitset word error: %d is out of bounds [0,1]", word)
}

func errInvalidOffset(offset uint) error {
	return fmt.Errorf("bitset offset error: %d is out of bounds [0,63]", offset)
}

func bitPos(pos uint) (uint, uint, error) {
	word := pos / 64
	if word > 1 {
		return 0, 0, errInvalidWord(word)
	}
	offset := pos % 64
	if offset > 63 {
		return 0, 0, errInvalidOffset(offset)
	}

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

func (b *BitSet128) Has(pos uint) bool {
	word, offset, _ := bitPos(pos)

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
		err := b.Set(uint(s[i]))
		if err != nil {
			return BitSet128{}, false
		}
	}
	return b, true
}
