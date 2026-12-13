package similarity

import (
	"math/bits"
)

type BitSet128 [2]uint64

func (b *BitSet128) Set(pos uint) {
	word := pos / 64
	offset := pos % 64

	b[word] |= uint64(1) << offset
}

func (b *BitSet128) Clear(pos uint) {
	word := pos / 64
	offset := pos % 64

	b[word] &^= uint64(1) << offset
}

func (b *BitSet128) Toggle(pos uint) {
	word := pos / 64
	offset := pos % 64

	b[word] ^= uint64(1) << offset
}

func (b BitSet128) Has(pos uint) bool {
	word := pos / 64
	offset := pos % 64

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

func BitSetFromString(s string) BitSet128 {
	var b BitSet128
	for i := 0; i < len(s); i++ {
		b.Set(uint(s[i]))
	}
	return b
}
