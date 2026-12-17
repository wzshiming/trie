package trie

import "unsafe"

const (
	// arenaChunkMin and arenaChunkMax bound the size in bytes of the chunks
	// an arena allocates: each new chunk doubles the last one, so a small
	// trie stays small and a large one allocates rarely.
	arenaChunkMin = 64
	arenaChunkMax = 4096
)

// trieArena holds the arenas a trie allocates what it stores from:
// the bytes of its keys, and its mappings, of type M, below the root.
type trieArena[M any] struct {
	bytes    arena[byte]
	mappings arena[M]
}

// arena hands out elements carved from shared chunks, so a trie does not
// allocate once for each key it stores or each mapping it creates.
//
// Nothing it hands out is freed on its own: a chunk lives as long as any
// element carved from it. That suits a trie, which never drops what it
// stores until it is dropped whole, but not memory that is replaced, such as
// the nodes of a mapping, which are copied each time they grow.
type arena[E any] struct {
	chunk []E
}

// alloc returns n zero elements, or nil if n is 0. Their capacity is n, so
// appending to them reallocates instead of overwriting the elements after
// them.
func (a *arena[E]) alloc(n int) []E {
	if n == 0 {
		return nil
	}
	var zero E
	size := int(unsafe.Sizeof(zero))
	if size == 0 {
		size = 1
	}
	chunkMin, chunkMax := arenaChunkMin/size, arenaChunkMax/size
	if chunkMin < 1 {
		chunkMin = 1
	}
	// More than a quarter of the largest chunk gets an allocation of its own;
	// less that does not fit starts a new chunk, so the room left in the
	// chunk it abandons is less than a quarter of the largest chunk.
	if n > chunkMax/4 {
		return make([]E, n)
	}
	if n > cap(a.chunk)-len(a.chunk) {
		c := 2 * cap(a.chunk)
		if c < chunkMin {
			c = chunkMin
		} else if c > chunkMax {
			c = chunkMax
		}
		if c < n {
			c = n
		}
		a.chunk = make([]E, 0, c)
	}
	off := len(a.chunk)
	a.chunk = a.chunk[:off+n]
	return a.chunk[off : off+n : off+n]
}

// clone returns a copy of s, or nil if s is empty.
func (a *arena[E]) clone(s []E) []E {
	out := a.alloc(len(s))
	copy(out, s)
	return out
}

// new returns a pointer to a zero element.
func (a *arena[E]) new() *E {
	return &a.alloc(1)[0]
}
