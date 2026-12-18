package trie

// blockCaps are the sizes of the blocks an arena allocates, in ascending
// order. Each is a quarter more than the one before, and one more, up to the
// 256 children a node can have: a child is held by value, so each spare
// element of a block costs a whole node, and sizes that doubled would cost
// too many.
var blockCaps = [...]uint16{1, 2, 3, 4, 6, 8, 11, 14, 18, 23, 29, 37, 47, 59, 74, 93, 117, 147, 184, 231, 256}

// blockClass returns the class of the smallest block with room for n
// elements, n at most 256: the index of its size in blockCaps.
func blockClass(n int) uint8 {
	c := uint8(0)
	for int(blockCaps[c]) < n {
		c++
	}
	return c
}

// chunkBits sets the largest chunk of an arena to 1<<chunkBits elements, and
// an arena to as many chunks; chunkMask is the bits of an index that are the
// place in the chunk.
const (
	chunkBits = 16
	chunkMask = 1<<chunkBits - 1
)

// arena holds elements in blocks. A block is a run of adjacent elements, at
// most 256, known by the index of its first: as many as its class has in
// blockCaps if alloc made it, any number if it was cut to measure.
//
// The elements are in chunks, each a quarter of what the arena held when
// alloc added it, up to 1<<chunkBits elements. So the blocks of a trie,
// however many, are a few objects to the garbage collector, which it need
// not scan if E holds no pointer; they cost an allocation only when a chunk
// is full; and none is copied to make room for more, so an element never
// moves.
//
// A block larger than a quarter of what the arena holds, as most are in a
// small one, has a chunk to itself, which a larger one replaces when the
// block outgrows it: nothing of it is left idle, as there would be little
// else to use that.
//
// An index is the number of the chunk above its low chunkBits bits, and the
// place in the chunk in those. Both are read off it without computing, so
// that finding the chunk does not hold up finding the element.
type arena[E any] struct {
	// chunks hold the elements. A chunk is as long as what blocks were cut
	// from it, which for all but the last is all of it; what is beyond the
	// length of the last is zero, and is cut into blocks as they are
	// needed. The first chunk holds nothing, so that 0 can stand for no
	// block.
	chunks [][]E
	// free holds, for each class up to the largest that had one, the blocks
	// of its size that are not in use. Every element of them is zero.
	free [][]uint32
	// spare is the first of spareLen adjacent elements, all zero, that are
	// in no block: those of the blocks released last. They are kept as one
	// run so that a block released next to them joins them, and blocks
	// larger than any of those released can be cut from them. Without it,
	// children that grow in turn, each outgrowing a block too small for
	// the next, would leave all those blocks idle.
	spare, spareLen uint32
	// held is how many elements blocks were cut from, and idle how many of
	// them are free now, in the free blocks and the spare run.
	held, idle uint32
}

// fits reports whether alloc can return a block of the class without adding
// a chunk.
func (a *arena[E]) fits(class uint8) bool {
	size := int(blockCaps[class])
	if int(a.spareLen) >= size {
		return true
	}
	if last := len(a.chunks) - 1; last >= 0 && cap(a.chunks[last])-len(a.chunks[last]) >= size {
		return true
	}
	for c := int(class); c < len(a.free); c++ {
		if len(a.free[c]) != 0 {
			return true
		}
	}
	return false
}

// alloc returns a block that is not in use, its elements zero, and its
// class: the one asked for, or the next one up where that had a free block
// with one element more.
func (a *arena[E]) alloc(class uint8) (uint32, uint8) {
	size := uint32(blockCaps[class])
	if a.idle == 0 {
		return a.cut(size, 0), class
	}
	if int(class) < len(a.free) {
		if free := a.free[class]; len(free) != 0 {
			a.free[class] = free[:len(free)-1]
			a.idle -= size
			return free[len(free)-1], class
		}
	}
	if a.spareLen >= size {
		at := a.spare
		a.spare, a.spareLen = at+size, a.spareLen-size
		a.idle -= size
		return at, class
	}
	// A free block of a larger class will do, cut down to size: better to
	// use one up than to leave it idle and use up the room for new blocks.
	for c := int(class) + 1; c < len(a.free); c++ {
		free := a.free[c]
		if len(free) == 0 {
			continue
		}
		at := free[len(free)-1]
		a.free[c] = free[:len(free)-1]
		rest := uint32(blockCaps[c]) - size
		if rest == 1 {
			// Little can use a single element: leave it to the block.
			a.idle -= size + 1
			return at, uint8(c)
		}
		a.idle -= size
		a.carve(at+size, rest)
		return at, class
	}
	return a.cut(size, 0), class
}

// cut returns a block of n elements, at most 256, that no block has held:
// from the last chunk or, if it has not as many left, from a new one. left
// is how many elements are yet to be cut, those of the block among them, if
// that is known, and 0 if not: see extend.
func (a *arena[E]) cut(n, left uint32) uint32 {
	last := len(a.chunks) - 1
	if last < 0 || cap(a.chunks[last])-len(a.chunks[last]) < int(n) {
		a.extend(n, left)
		last = len(a.chunks) - 1
	}
	at := len(a.chunks[last])
	a.chunks[last] = a.chunks[last][:at+int(n)]
	a.held += n
	return uint32(last)<<chunkBits | uint32(at)
}

// extend adds a chunk with room for the left elements that are yet to be
// cut, so that they take no more than they need. If left is 0, which is
// when more may be cut than is known now, the room is for a quarter of the
// elements the arena holds: chunks then stay few, and the room unused under
// a quarter. Either way it is for no fewer than n elements, and no more than
// a chunk holds.
func (a *arena[E]) extend(n, left uint32) {
	if last := len(a.chunks) - 1; last < 0 {
		// The chunk that holds nothing, and room for the first few.
		a.chunks = make([][]E, 1, 4)
	} else if chunk := a.chunks[last]; len(chunk) != cap(chunk) {
		// What the last chunk has left is too little for the block that
		// is wanted: smaller ones can have it.
		rest := uint32(cap(chunk) - len(chunk))
		a.chunks[last] = chunk[:cap(chunk)]
		a.held += rest
		a.idle += rest
		a.carve(uint32(last)<<chunkBits|uint32(len(chunk)), rest)
	}
	if len(a.chunks) > chunkMask {
		panic("trie: too many nodes")
	}
	size := left
	if size == 0 {
		size = a.held / 4
	}
	if size < n {
		size = n
	}
	if size > 1<<chunkBits {
		size = 1 << chunkBits
	}
	a.chunks = append(a.chunks, make([]E, 0, size))
}

// alone reports whether the block at of n elements has its chunk to itself.
func (a *arena[E]) alone(at, n uint32) bool {
	return at&chunkMask == 0 && cap(a.chunks[at>>chunkBits]) == int(n)
}

// swell makes the block at, which has its chunk to itself, one of the
// class, which is larger, with the same elements and at the same index: it
// replaces the chunk.
func (a *arena[E]) swell(at uint32, class uint8) {
	old := a.chunks[at>>chunkBits]
	chunk := make([]E, blockCaps[class])
	copy(chunk, old)
	a.chunks[at>>chunkBits] = chunk
	a.held += uint32(len(chunk) - len(old))
}

// release takes the block at of n elements out of use.
func (a *arena[E]) release(at, n uint32) {
	// Zero it, so that it is as alloc returns it, and so that what its
	// elements point to is not kept from the garbage collector.
	var zero E
	block := a.run(at, int(n))
	for i := range block {
		block[i] = zero
	}
	a.idle += n
	if a.spareLen != 0 {
		// An index whose place in the chunk is 0 starts a chunk: what
		// ends there is at the end of the chunk before, not next to it.
		if end := a.spare + a.spareLen; at == end && end&chunkMask != 0 {
			a.spareLen += n
			return
		}
		if end := at + n; end == a.spare && end&chunkMask != 0 {
			a.spare, a.spareLen = at, a.spareLen+n
			return
		}
		a.carve(a.spare, a.spareLen)
	}
	a.spare, a.spareLen = at, n
}

// carve makes free blocks of the n adjacent elements from at on, which are
// zero and in no block: the largest that hold them, but for not leaving a
// single element over, which little can use.
func (a *arena[E]) carve(at, n uint32) {
	for c := len(blockCaps) - 1; n != 0; c-- {
		for size := uint32(blockCaps[c]); n >= size && n-size != 1; n -= size {
			if c >= len(a.free) {
				// The largest class comes first: the rest fit too.
				a.free = append(a.free, make([][]uint32, c+1-len(a.free))...)
			}
			a.free[c] = append(a.free[c], at)
			at += size
		}
	}
}

// run returns the first n elements of the block at.
func (a *arena[E]) run(at uint32, n int) []E {
	first := int(at & chunkMask)
	return a.chunks[at>>chunkBits][first : first+n]
}

// elem returns element i of the block at. It takes the chunk from at alone,
// not from the index of the element, at+i, so that loading the chunk does
// not wait for i, which takes longer to work out.
func (a *arena[E]) elem(at uint32, i int) *E {
	return &a.chunks[at>>chunkBits][int(at&chunkMask)+i]
}
