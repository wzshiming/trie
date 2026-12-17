package trie

import (
	"math/bits"
)

// children is the children of a trie node, keyed by the byte that leads to each.
// N is the node type, so the trie and the suffix trie both use it.
//
// They are stored sparsely: bitmap marks which bytes have a child,
// and nodes holds those children in ascending byte order.
type children[N any] struct {
	bitmap [4]uint64
	nodes  []*N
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
	return ch.nodes[i]
}

// setChild sets the child for c, inserting it in byte order if absent.
func (ch *children[N]) setChild(c byte, n *N) {
	i, ok := ch.index(c)
	if ok {
		ch.nodes[i] = n
		return
	}
	ch.bitmap[c>>6] |= uint64(1) << (c & 63)
	ch.nodes = append(ch.nodes, nil)
	copy(ch.nodes[i+1:], ch.nodes[i:])
	ch.nodes[i] = n
}

// each calls f for every child in ascending byte order until f returns false,
// and reports whether it visited every child.
func (ch *children[N]) each(f func(c byte, n *N) bool) bool {
	i := 0
	for word, w := range ch.bitmap {
		for ; w != 0; w &= w - 1 {
			if !f(byte(word<<6|bits.TrailingZeros64(w)), ch.nodes[i]) {
				return false
			}
			i++
		}
	}
	return true
}
