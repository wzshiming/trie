package trie

// SuffixTrie is a trie tree that matches keys from their end:
// Get returns the val of the longest stored key that is a suffix of the lookup key.
//
// It follows the same concurrency rules as Trie: Put is not safe to run
// concurrently with any other operation, the read-only ones may run concurrently.
type SuffixTrie[T any] struct {
	// trie stores every key reversed, so a suffix of a key is a prefix here.
	trie Trie[T]
	// buf is the scratch Put reverses keys into.
	buf []byte
}

// NewSuffixTrie returns a new SuffixTrie.
func NewSuffixTrie[T any]() *SuffixTrie[T] {
	return &SuffixTrie[T]{}
}

// String returns format trie in a friendly; keys are shown reversed, as they are stored.
func (t *SuffixTrie[T]) String() string {
	return t.trie.String()
}

// Put sets the val in the trie for a key; the key is copied, an empty key is rejected.
func (t *SuffixTrie[T]) Put(key []byte, val T) (finish bool) {
	t.buf = appendReversed(t.buf[:0], key)
	return t.trie.Put(t.buf, val)
}

// Get returns the val of the longest stored key that is a suffix of key.
// finish reports whether any stored key matched; if none did, val is the zero value.
func (t *SuffixTrie[T]) Get(key []byte) (val T, finish bool) {
	return t.trie.mapping.getSuffix(key)
}

// All returns an iterator over the keys and values in the trie, in ascending
// order of the reversed keys, so keys that share a suffix are adjacent. It has
// the type of iter.Seq2[[]byte, T], so from Go 1.23 it can be ranged over, and
// the loop can stop early. The key is a reused buffer, valid only until the
// next iteration; copy it to keep it.
func (t *SuffixTrie[T]) All() func(yield func(k []byte, v T) bool) {
	return func(yield func(k []byte, v T) bool) {
		buf := make([]byte, 0, t.trie.depth)
		t.trie.All()(func(k []byte, v T) bool {
			return yield(appendReversed(buf, k), v)
		})
	}
}

// Size returns the size of the trie.
func (t *SuffixTrie[T]) Size() int {
	return t.trie.Size()
}

// Depth returns the depth of the trie.
func (t *SuffixTrie[T]) Depth() int {
	return t.trie.Depth()
}

// getSuffix is Get reading key from its last byte to its first: m holds reversed
// keys, and it returns the val of the longest one whose reverse is a suffix of key.
func (m *Mapping[T]) getSuffix(key []byte) (val T, finish bool) {
	for len(key) != 0 {
		last := len(key) - 1
		child := m.child(key[last])
		if child == nil || !hasReversedSuffix(key[:last], child.zip) {
			break
		}
		key = key[:last-len(child.zip)]
		if child.has {
			val, finish = child.data, true
		}
		if child.mapping == nil {
			break
		}
		m = child.mapping
	}
	return val, finish
}

// hasReversedSuffix reports whether s ends with the reverse of suffix.
func hasReversedSuffix(s, suffix []byte) bool {
	if len(s) < len(suffix) {
		return false
	}
	last := len(s) - 1
	for i, c := range suffix {
		if s[last-i] != c {
			return false
		}
	}
	return true
}

// appendReversed appends the bytes of s to dst in reverse order.
func appendReversed(dst, s []byte) []byte {
	for i := len(s) - 1; i >= 0; i-- {
		dst = append(dst, s[i])
	}
	return dst
}
