package trie

import (
	"bytes"
)

// SuffixTrie is a suffix trie tree implementation, the mirror image of Trie:
// it matches keys from their end, so Get returns the val of the longest stored
// key that is a suffix of the lookup key.
//
// It follows the same concurrency rules as Trie: Put, Delete and Compact are
// not safe to run concurrently with any other operation, the read-only ones
// may run concurrently.
type SuffixTrie[T any] struct {
	depth int
	size  int
	// store holds the nodes, the bytes they compress and the mappings.
	store store[node[T]]
}

// NewSuffixTrie returns a new SuffixTrie.
func NewSuffixTrie[T any]() *SuffixTrie[T] {
	return &SuffixTrie[T]{}
}

// mapping returns the mapping of the root.
func (t *SuffixTrie[T]) mapping() suffixMapping[T] {
	return suffixMapping[T]{&t.store.root, &t.store}
}

// String returns format trie in a friendly.
func (t *SuffixTrie[T]) String() string {
	return t.mapping().String()
}

// All returns an iterator over the keys and values in the trie, in ascending
// order of the reversed keys, so keys that share a suffix are adjacent. It has
// the type of iter.Seq2[[]byte, T], so from Go 1.23 it can be ranged over, and
// the loop can stop early. The key is a reused buffer, valid only until the
// next iteration; copy it to keep it.
func (t *SuffixTrie[T]) All() func(yield func(k []byte, v T) bool) {
	return func(yield func(k []byte, v T) bool) {
		buf := make([]byte, t.depth)
		t.mapping().walk(buf, len(buf), yield)
	}
}

// WithSuffix returns an iterator over the keys that end with suffix, and
// their values, in ascending order of the reversed keys: what All yields of
// them. An empty suffix is one that every key ends with. As with All, the
// key is a reused buffer, valid only until the next iteration.
func (t *SuffixTrie[T]) WithSuffix(suffix []byte) func(yield func(k []byte, v T) bool) {
	return func(yield func(k []byte, v T) bool) {
		buf := make([]byte, t.depth)
		t.mapping().walkSuffix(buf, len(buf), suffix, yield)
	}
}

// Suffixes returns an iterator over the stored keys that are suffixes of
// key, and their values, from the shortest to the longest, which is the one
// Get returns. Each is yielded as the part of key that it is,
// key[len(key)-n:], not as a copy of it.
func (t *SuffixTrie[T]) Suffixes(key []byte) func(yield func(k []byte, v T) bool) {
	return func(yield func(k []byte, v T) bool) {
		s := &t.store
		m := &s.root
		rest := key
		for len(rest) != 0 {
			last := len(rest) - 1
			child := m.child(s, rest[last])
			if child == nil {
				return
			}
			rest = rest[:last]
			zip := s.bytes[child.zip : child.zip+uint64(child.zipLen)]
			if !bytes.HasSuffix(rest, zip) {
				return
			}
			rest = rest[:len(rest)-len(zip)]
			if child.has && !yield(key[len(rest):len(key):len(key)], child.data) {
				return
			}
			if child.mapping == 0 {
				return
			}
			m = s.mappings.at(child.mapping)
		}
	}
}

// Put sets the val in the trie for a key; the key is copied, an empty key is rejected.
func (t *SuffixTrie[T]) Put(key []byte, val T) (finish bool) {
	if len(key) == 0 {
		return false
	}
	if t.mapping().put(key, val) {
		t.size++
	}
	if t.depth < len(key) {
		t.depth = len(key)
	}
	return true
}

// Get returns the val of the longest stored key that is a suffix of key, and
// its length n, so that key[len(key)-n:] is that stored key; ok reports
// whether any stored key matched, and if none did, val is the zero value and
// n is 0.
func (t *SuffixTrie[T]) Get(key []byte) (val T, n int, ok bool) {
	s := &t.store
	m := &s.root
	// match is the node where the longest stored key matched so far ends,
	// and left how much of key is left before it. Holding the node rather
	// than its data and length leaves the loop fewer values to keep.
	var match *node[T]
	left := 0
	rest := key
	for len(rest) != 0 {
		last := len(rest) - 1
		// This is m.child, written out: it is too big for the compiler to
		// inline, and the call would be a good part of a short lookup.
		i, found := m.index(rest[last])
		if !found {
			break
		}
		child := s.nodes.elem(m.nodes, i)
		rest = rest[:last]
		if child.zipLen != 0 {
			zip := s.bytes[child.zip : child.zip+uint64(child.zipLen)]
			if !bytes.HasSuffix(rest, zip) {
				break
			}
			rest = rest[:len(rest)-len(zip)]
		}
		if child.has {
			match, left = child, len(rest)
		}
		if child.mapping == 0 {
			break
		}
		m = s.mappings.at(child.mapping)
	}
	if match == nil {
		return val, 0, false
	}
	return match.data, len(key) - left, true
}

// Delete removes key from the trie and returns its val; ok reports whether
// the key was stored, and if it was not, val is the zero value. Only that
// key is removed, not those it is a suffix of.
//
// The trie is left as if the key had never been put, but for Depth, which
// may still count it, and for the memory it took: that is used again for
// keys put later, and Compact gives it back. Deleting the last key gives all
// of it back.
func (t *SuffixTrie[T]) Delete(key []byte) (val T, ok bool) {
	if len(key) == 0 {
		return val, false
	}
	if val, ok = t.mapping().delete(key); !ok {
		return val, false
	}
	t.size--
	if t.size == 0 {
		t.store, t.depth = store[node[T]]{}, 0
	} else {
		sweep(&t.store)
	}
	return val, true
}

// Compact rebuilds the trie in as little memory as it needs, laid out in
// the order of its reversed keys, the order of All, as Trie.Compact does in
// that of its keys: see there for what it is for and what it costs.
func (t *SuffixTrie[T]) Compact() {
	t.depth = compact(&t.store)
}

// Size returns the size of the trie.
func (t *SuffixTrie[T]) Size() int {
	return t.size
}

// Depth returns the length of the longest key in the trie. After a Delete it
// may be that of a longer key that is no longer in it, until Compact.
func (t *SuffixTrie[T]) Depth() int {
	return t.depth
}
