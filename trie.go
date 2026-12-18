package trie

import (
	"bytes"
)

// Trie is a trie tree implementation.
//
// Put, Delete and Compact are not safe to run concurrently with any other
// operation, the read-only ones may run concurrently.
type Trie[T any] struct {
	depth int
	size  int
	// store holds the nodes, the bytes they compress and the mappings.
	store store[node[T]]
}

// NewTrie returns a new Trie.
func NewTrie[T any]() *Trie[T] {
	return &Trie[T]{}
}

// mapping returns the mapping of the root.
func (t *Trie[T]) mapping() mapping[T] {
	return mapping[T]{&t.store.root, &t.store}
}

// String returns format trie in a friendly.
func (t *Trie[T]) String() string {
	return t.mapping().String()
}

// All returns an iterator over the keys and values in the trie, in ascending
// key order. It has the type of iter.Seq2[[]byte, T], so from Go 1.23 it can
// be ranged over, and the loop can stop early. The key is a reused buffer,
// valid only until the next iteration; copy it to keep it.
func (t *Trie[T]) All() func(yield func(k []byte, v T) bool) {
	return func(yield func(k []byte, v T) bool) {
		buf := make([]byte, 0, t.depth)
		t.mapping().walk(buf, yield)
	}
}

// WithPrefix returns an iterator over the keys that start with prefix, and
// their values, in ascending key order: what All yields of them. An empty
// prefix is one that every key starts with. As with All, the key is a reused
// buffer, valid only until the next iteration.
func (t *Trie[T]) WithPrefix(prefix []byte) func(yield func(k []byte, v T) bool) {
	return func(yield func(k []byte, v T) bool) {
		buf := make([]byte, 0, t.depth)
		t.mapping().walkPrefix(buf, prefix, yield)
	}
}

// Prefixes returns an iterator over the stored keys that are prefixes of
// key, and their values, from the shortest to the longest, which is the one
// Get returns. Each is yielded as the part of key that it is, key[:n], not
// as a copy of it.
func (t *Trie[T]) Prefixes(key []byte) func(yield func(k []byte, v T) bool) {
	return func(yield func(k []byte, v T) bool) {
		s := &t.store
		m := &s.root
		rest := key
		for len(rest) != 0 {
			child := m.child(s, rest[0])
			if child == nil {
				return
			}
			rest = rest[1:]
			zip := s.bytes[child.zip : child.zip+uint64(child.zipLen)]
			if !bytes.HasPrefix(rest, zip) {
				return
			}
			rest = rest[len(zip):]
			if n := len(key) - len(rest); child.has && !yield(key[:n:n], child.data) {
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
func (t *Trie[T]) Put(key []byte, val T) (finish bool) {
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

// Get returns the val of the longest stored key that is a prefix of key, and
// its length n, so that key[:n] is that stored key; ok reports whether any
// stored key matched, and if none did, val is the zero value and n is 0.
func (t *Trie[T]) Get(key []byte) (val T, n int, ok bool) {
	s := &t.store
	m := &s.root
	// match is the node where the longest stored key matched so far ends,
	// and left how much of key is left after it. Holding the node rather
	// than its data and length leaves the loop fewer values to keep.
	var match *node[T]
	left := 0
	rest := key
	for len(rest) != 0 {
		// This is m.child, written out: it is too big for the compiler to
		// inline, and the call would be a good part of a short lookup.
		i, found := m.index(rest[0])
		if !found {
			break
		}
		child := s.nodes.elem(m.nodes, i)
		rest = rest[1:]
		if child.zipLen != 0 {
			zip := s.bytes[child.zip : child.zip+uint64(child.zipLen)]
			if !bytes.HasPrefix(rest, zip) {
				break
			}
			rest = rest[len(zip):]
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
// key is removed, not those it is a prefix of.
//
// The trie is left as if the key had never been put, but for Depth, which
// may still count it, and for the memory it took: that is used again for
// keys put later, and Compact gives it back. Deleting the last key gives all
// of it back.
func (t *Trie[T]) Delete(key []byte) (val T, ok bool) {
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
// the order of its keys. It is for a trie that is built and from then on
// mostly read: Put leaves room for more keys, and lays a trie out in the
// order its keys were put.
//
// After it, ranging over All reads the memory from end to end, and so do
// lookups that come in key order. Lookups in no particular order cost what
// they did, and those that come in the order the keys were put, where that
// is not key order, lose what the old layout did for them.
//
// Compact takes time in proportion to the size of the trie, and until it
// returns, the memory of a second one. The trie takes more keys after it as
// before. Like Put and Delete, it must not be called while ranging over the
// trie.
func (t *Trie[T]) Compact() {
	t.depth = compact(&t.store)
}

// Size returns the size of the trie.
func (t *Trie[T]) Size() int {
	return t.size
}

// Depth returns the length of the longest key in the trie. After a Delete it
// may be that of a longer key that is no longer in it, until Compact.
func (t *Trie[T]) Depth() int {
	return t.depth
}
