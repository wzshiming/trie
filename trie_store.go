package trie

import (
	"math"
)

// store holds what a trie is made of: the bytes its nodes compress; the
// children of its root, and those of the nodes below it, which a node refers
// to by number; and the nodes themselves, of type N, in the blocks that
// children refer to by index.
//
// None of them holds a pointer, unless N does: however large the trie, the
// garbage collector has only the bytes and the few chunks of the mappings
// and of the nodes to mark.
type store[N any] struct {
	bytes    []byte
	root     children[N]
	mappings slab[children[N]]
	nodes    arena[N]
}

// addBytes appends b to the stored bytes and returns the offset it starts at.
func (s *store[N]) addBytes(b []byte) uint64 {
	off := uint64(len(s.bytes))
	s.bytes = append(s.bytes, b...)
	return off
}

// packIdle sets how many nodes may be idle, in blocks that children outgrew
// and none took up, before the store packs them: one for each packIdle in use.
const packIdle = 4

// packFor is called before a block of the class is allocated for nodes. If
// the arena has to add a chunk for it while more nodes are idle than packIdle
// allows, it packs the nodes instead: a pointer to a node is not valid after
// that.
func (s *store[N]) packFor(class uint8) {
	a := &s.nodes
	if a.idle > (a.held-a.idle)/packIdle && !a.fits(class) {
		s.pack()
	}
}

// pack moves the nodes to a new arena, where the blocks in use lie one after
// another with none free between them, and leaves the old one to the garbage
// collector. It moves every node in use; packFor has it do so only when a
// quarter as many were left idle since the last time, which is four nodes
// moved, at most, for each that a block was released with.
func (s *store[N]) pack() {
	from := &s.nodes
	var to arena[N]
	if used := from.held - from.idle; used != 0 {
		to.extend(0, used)
	}
	s.root.move(from, &to)
	for _, chunk := range s.mappings.chunks {
		for i := range chunk {
			chunk[i].move(from, &to)
		}
	}
	s.nodes = to
}

// slabShift sets the largest chunk of a slab to 1<<slabShift elements, and
// slabMask is the bits of a number that are the place in the chunk. slabMax
// is how many elements a slab holds at most: those of as many chunks as a
// number can name, of which the first slabShift are smaller, and one may be
// short of its size by all but an element: see want.
const (
	slabShift = 10
	slabMask  = 1<<slabShift - 1
	slabMax   = (math.MaxUint32>>slabShift - slabShift) << slabShift
)

// slab holds elements, each known by a number that is not 0, in the order
// they are added. An element never moves, so a pointer to one stays valid as
// more are added.
//
// It keeps them in chunks that double in size from one element up to
// 1<<slabShift elements, then stay that size: a small slab stays small, and
// a large one allocates rarely. One made to hold a known number of elements
// is no larger than they need: see want. A number is that of the chunk
// above its low slabShift bits, and the place in the chunk in those, so
// finding an element takes no computing but the load of its chunk.
type slab[E any] struct {
	// chunks hold the elements, each as long as those added to it. The
	// first holds none, so that no element is numbered 0.
	chunks [][]E
	// len is how many elements there are.
	len uint32
	// want is how many elements the slab was made to hold, if it was made
	// for a known number. The chunk that the last of them is in has room
	// for no more: the slab then takes no more memory than they need, at
	// the cost of the numbers that chunk has no element for.
	want uint32
}

// add appends a zero element and returns its number and a pointer to it.
func (s *slab[E]) add() (uint32, *E) {
	if s.len == slabMax {
		panic("trie: too many mappings")
	}
	c := len(s.chunks) - 1
	if c < 1 || len(s.chunks[c]) == cap(s.chunks[c]) {
		if c < 0 {
			// The chunk that holds nothing, and room for the first few.
			s.chunks = make([][]E, 1, 4)
			c = 0
		}
		size := uint32(1) << slabShift
		if c < slabShift {
			size = 1 << c
		}
		if s.len < s.want && s.want-s.len < size {
			size = s.want - s.len
		}
		s.chunks = append(s.chunks, make([]E, 0, size))
		c++
	}
	off := len(s.chunks[c])
	s.chunks[c] = s.chunks[c][:off+1]
	s.len++
	return uint32(c)<<slabShift | uint32(off), &s.chunks[c][off]
}

// at returns the element numbered i, which must have been added.
func (s *slab[E]) at(i uint32) *E {
	return &s.chunks[i>>slabShift][i&slabMask]
}
