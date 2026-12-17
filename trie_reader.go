package trie

import (
	"errors"
	"io"
)

// ErrNotFound is returned by MatchWithReader when no stored key is a prefix of the data read.
var ErrNotFound = errors.New("trie: not found")

// MatchWithReader returns most matching handler and prefix bytes data to use for the given reader.
func (t *Trie[T]) MatchWithReader(r io.Reader) (handler T, prefix []byte, err error) {
	if t.Size() == 0 {
		return handler, nil, ErrNotFound
	}
	c := cursor[T]{m: t.mapping()}
	off := 0
	prefix = make([]byte, t.Depth())
	for {
		count, err := r.Read(prefix[off:])
		if count > 0 {
			c.feed(prefix[off : off+count])
			off += count
			if !c.more() {
				break
			}
		}
		if err != nil {
			return c.val, prefix[:off], err
		}
		if count == 0 {
			break
		}
	}
	if !c.found {
		return handler, prefix[:off], ErrNotFound
	}
	return c.val, prefix[:off], nil
}

// cursor matches input against the trie incrementally, so each byte is examined once
// however the input is split across reads.
type cursor[T any] struct {
	// m holds node, or when node is nil the children to try for the
	// next byte; it has nil children once no stored key can extend the input.
	m mapping[T]
	// node is the child whose zip is partially matched, or nil between nodes.
	node *node[T]
	// zip is the zip of node, and matched how many of its bytes have matched.
	zip     []byte
	matched int
	// val is the value of the longest stored key matched so far, if found.
	val   T
	found bool
}

// feed advances the cursor over input.
func (c *cursor[T]) feed(input []byte) {
	for _, b := range input {
		if c.node == nil {
			if c.m.children == nil {
				return
			}
			c.node = c.m.child(c.m.store, b)
			if c.node == nil {
				c.m = mapping[T]{}
				return
			}
			c.zip, c.matched = c.m.zip(c.node), 0
		} else {
			if c.zip[c.matched] != b {
				c.m, c.node = mapping[T]{}, nil
				return
			}
			c.matched++
		}
		if c.matched == len(c.zip) {
			if c.node.has {
				c.val, c.found = c.node.data, true
			}
			c.m, c.node = c.m.below(c.node), nil
		}
	}
}

// more reports whether a stored key strictly extends the input fed so far.
// The children of m, if not nil, always hold a child: mappings are only
// created to hold one.
func (c *cursor[T]) more() bool {
	return c.node != nil || c.m.children != nil
}
