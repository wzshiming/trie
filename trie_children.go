package trie

import (
	"math/bits"
)

// children is the children of a trie node, keyed by the byte that leads to each.
// N is the node type.
//
// They are stored sparsely: bitmap marks which bytes have a child, and a
// block of an arena holds those children in ascending byte order.
// The children are held by value, so reaching one costs no pointer hop
// and adding one costs no allocation of its own. A pointer to a child is
// valid only until a child is next added in the same store, or the store is
// compacted: its own children may then move to a larger block, and the
// store may pack all its nodes.
//
// It holds no pointer: the methods that reach the children take the store
// whose arena they are in, which must be the same one every time, and which
// must hold the children themselves, as its root or among its mappings, so
// that it finds them when it packs the nodes.
type children[N any] struct {
	bitmap [4]uint64
	// nodes is the block of the arena that holds the children, or 0 until
	// they have one; cap is how many children it has room for, and len how
	// many there are.
	nodes uint32
	len   uint16
	cap   uint16
}

// index returns the position in the block of the child for c, and whether it exists.
func (ch *children[N]) index(c byte) (int, bool) {
	word, bit := c>>6, uint64(1)<<(c&63)
	i := bits.OnesCount64(ch.bitmap[word] & (bit - 1))
	for _, w := range ch.bitmap[:word] {
		i += bits.OnesCount64(w)
	}
	return i, ch.bitmap[word]&bit != 0
}

// child returns the child for c, or nil.
func (ch *children[N]) child(s *store[N], c byte) *N {
	i, ok := ch.index(c)
	if !ok {
		return nil
	}
	return s.nodes.elem(ch.nodes, i)
}

// setChild sets the child for c, inserting it in byte order if absent, which
// may move nodes of the store: see grow.
func (ch *children[N]) setChild(s *store[N], c byte, n N) {
	i, ok := ch.index(c)
	if ok {
		*s.nodes.elem(ch.nodes, i) = n
		return
	}
	if ch.len == ch.cap {
		// A quarter more room, not double as append would make it.
		ch.grow(s, int(ch.len)+1)
	}
	ch.bitmap[c>>6] |= uint64(1) << (c & 63)
	ch.len++
	nodes := s.nodes.run(ch.nodes, int(ch.len))
	copy(nodes[i+1:], nodes[i:])
	nodes[i] = n
}

// removeChild removes the child for c, which there must be. The block keeps
// its room.
func (ch *children[N]) removeChild(s *store[N], c byte) {
	i, _ := ch.index(c)
	nodes := s.nodes.run(ch.nodes, int(ch.len))
	copy(nodes[i:], nodes[i+1:])
	// What is beyond the children is zero, as in a new block, and keeps
	// nothing from the garbage collector.
	var zero N
	nodes[len(nodes)-1] = zero
	ch.len--
	ch.bitmap[c>>6] &^= uint64(1) << (c & 63)
}

// first returns the byte that leads to the first child, which there must be.
func (ch *children[N]) first() byte {
	word := 0
	for ch.bitmap[word] == 0 {
		word++
	}
	return byte(word<<6 | bits.TrailingZeros64(ch.bitmap[word]))
}

// grow moves the children to a block with room for n of them, at most 256.
// The store may pack its nodes to make that room: a pointer to any of them
// is not valid after it.
func (ch *children[N]) grow(s *store[N], n int) {
	class := blockClass(n)
	if ch.nodes != 0 && s.nodes.alone(ch.nodes, uint32(ch.cap)) {
		s.nodes.swell(ch.nodes, class)
		ch.cap = blockCaps[class]
		return
	}
	s.packFor(class)
	at, class := s.nodes.alloc(class)
	if ch.nodes != 0 {
		copy(s.nodes.run(at, int(ch.len)), s.nodes.run(ch.nodes, int(ch.len)))
		s.nodes.release(ch.nodes, uint32(ch.cap))
	}
	ch.nodes, ch.cap = at, blockCaps[class]
}

// move moves the children from their block in one arena to a new one, with
// as much room, cut from another.
func (ch *children[N]) move(from, to *arena[N]) {
	if ch.nodes == 0 {
		return
	}
	at := to.cut(uint32(ch.cap), 0)
	copy(to.run(at, int(ch.len)), from.run(ch.nodes, int(ch.len)))
	ch.nodes = at
}

// each calls f for every child in ascending byte order until f returns false,
// and reports whether it visited every child.
func (ch *children[N]) each(s *store[N], f func(c byte, n *N) bool) bool {
	if ch.len == 0 {
		return true
	}
	nodes := s.nodes.run(ch.nodes, int(ch.len))
	i := 0
	for word, w := range ch.bitmap {
		for ; w != 0; w &= w - 1 {
			if !f(byte(word<<6|bits.TrailingZeros64(w)), &nodes[i]) {
				return false
			}
			i++
		}
	}
	return true
}
