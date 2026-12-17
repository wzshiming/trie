package trie

import (
	"math/bits"
)

// children is the children of a trie node, keyed by the byte that leads to each.
// N is the node type, so the trie and the suffix trie both use it.
//
// They are stored sparsely: bitmap marks which bytes have a child,
// and nodes holds those children in ascending byte order.
// The children are held by value, so reaching one costs no pointer hop
// and adding one costs no allocation of its own; a pointer to a child is
// valid only until the next setChild on the same children.
type children[N any] struct {
	bitmap [4]uint64
	nodes  []N
}

// index returns the position in nodes of the child for c, and whether it exists.
func (ch *children[N]) index(c byte) (int, bool) {
	word, bit := c>>6, uint64(1)<<(c&63)
	i := bits.OnesCount64(ch.bitmap[word] & (bit - 1))
	for _, w := range ch.bitmap[:word] {
		i += bits.OnesCount64(w)
	}
	return i, ch.bitmap[word]&bit != 0
}

// child returns the child for c, or nil.
func (ch *children[N]) child(c byte) *N {
	if ch.bitmap[c>>6]&(uint64(1)<<(c&63)) == 0 {
		return nil
	}
	i, _ := ch.index(c)
	return &ch.nodes[i]
}

// setChild sets the child for c, inserting it in byte order if absent.
func (ch *children[N]) setChild(c byte, n N) {
	i, ok := ch.index(c)
	if ok {
		ch.nodes[i] = n
		return
	}
	ch.bitmap[c>>6] |= uint64(1) << (c & 63)
	if len(ch.nodes) == cap(ch.nodes) {
		ch.grow(len(ch.nodes) + len(ch.nodes)/4 + 1)
	}
	ch.nodes = ch.nodes[:len(ch.nodes)+1]
	copy(ch.nodes[i+1:], ch.nodes[i:])
	ch.nodes[i] = n
}

// grow sets the capacity of nodes to n, at most 256.
//
// setChild grows nodes by a quarter, not by doubling as append does:
// a child is held by value, so each spare slot costs a whole node.
func (ch *children[N]) grow(n int) {
	if n > 256 {
		n = 256
	}
	nodes := make([]N, len(ch.nodes), n)
	copy(nodes, ch.nodes)
	ch.nodes = nodes
}

// each calls f for every child in ascending byte order until f returns false,
// and reports whether it visited every child.
func (ch *children[N]) each(f func(c byte, n *N) bool) bool {
	i := 0
	for word, w := range ch.bitmap {
		for ; w != 0; w &= w - 1 {
			if !f(byte(word<<6|bits.TrailingZeros64(w)), &ch.nodes[i]) {
				return false
			}
			i++
		}
	}
	return true
}
