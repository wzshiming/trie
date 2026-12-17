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
	c := cursor[T]{mapping: &t.mapping}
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
	// mapping holds the children to try for the next byte when node is nil;
	// nil once no stored key can extend the input.
	mapping *Mapping[T]
	// node is the child whose zip is partially matched, or nil between nodes.
	node *node[T]
	// zip is how many bytes of node.zip have matched.
	zip int
	// val is the value of the longest stored key matched so far, if found.
	val   T
	found bool
}

// feed advances the cursor over input.
func (c *cursor[T]) feed(input []byte) {
	for _, b := range input {
		if c.node == nil {
			if c.mapping == nil {
				return
			}
			c.node = c.mapping.child(b)
			if c.node == nil {
				c.mapping = nil
				return
			}
			c.zip = 0
		} else {
			if c.node.zip[c.zip] != b {
				c.mapping, c.node = nil, nil
				return
			}
			c.zip++
		}
		if c.zip == len(c.node.zip) {
			if c.node.has {
				c.val, c.found = c.node.data, true
			}
			c.mapping, c.node = c.node.mapping, nil
		}
	}
}

// more reports whether a stored key strictly extends the input fed so far.
// A non-nil mapping always holds a child: mappings are only created to hold one.
func (c *cursor[T]) more() bool {
	return c.node != nil || c.mapping != nil
}
