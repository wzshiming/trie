package trie

import (
	"math"
	"math/bits"
)

// store holds what a trie keeps below its root: the bytes its nodes compress,
// and its mappings, of type M, which nodes refer to by number.
type store[M any] struct {
	bytes    []byte
	mappings slab[M]
}

// addBytes appends b to the stored bytes and returns the offset it starts at.
func (s *store[M]) addBytes(b []byte) uint64 {
	off := uint64(len(s.bytes))
	s.bytes = append(s.bytes, b...)
	return off
}

// slabShift sets the largest chunk of a slab to 1<<slabShift elements.
const slabShift = 10

// slab holds elements numbered from 1 in the order they are added. An element
// never moves, so a pointer to one stays valid as more are added.
//
// It keeps them in chunks that double in size from one element up to
// 1<<slabShift elements, then stay that size: a small slab stays small, a
// large one allocates rarely, and finding an element by its number takes no
// more than a few instructions and the load of its chunk.
type slab[E any] struct {
	chunks [][]E
	len    uint32
}

// add appends a zero element and returns its number and a pointer to it.
func (s *slab[E]) add() (uint32, *E) {
	if s.len == math.MaxUint32 {
		panic("trie: too many mappings")
	}
	s.len++
	c, off := slabLocate(s.len)
	if int(c) == len(s.chunks) {
		size := 1 << slabShift
		if c < slabShift {
			size = 1 << c
		}
		s.chunks = append(s.chunks, make([]E, size))
	}
	return s.len, &s.chunks[c][off]
}

// at returns the element numbered i, which must have been added.
func (s *slab[E]) at(i uint32) *E {
	c, off := slabLocate(i)
	return &s.chunks[c][off]
}

// slabLocate returns the chunk that holds the element numbered i, i >= 1,
// and its offset in that chunk.
//
// Chunk c up to slabShift holds 1<<c elements, those numbered from 1<<c, so
// the highest set bit of i names its chunk. Each chunk after it holds
// 1<<slabShift elements, from 2<<slabShift on.
func slabLocate(i uint32) (chunk, off uint32) {
	if i < 2<<slabShift {
		chunk = uint32(bits.Len32(i)) - 1
		return chunk, i - 1<<chunk
	}
	i -= 2 << slabShift
	return slabShift + 1 + i>>slabShift, i & (1<<slabShift - 1)
}
