package trie

// SuffixTrie is a suffix trie tree implementation, the mirror image of Trie:
// it matches keys from their end, so Get returns the val of the longest stored
// key that is a suffix of the lookup key.
//
// It follows the same concurrency rules as Trie: Put is not safe to run
// concurrently with any other operation, the read-only ones may run concurrently.
type SuffixTrie[T any] struct {
	mapping SuffixMapping[T]
	depth   int
	size    int
	// store holds the bytes the nodes compress and the mappings below the root.
	store store[SuffixMapping[T]]
}

// NewSuffixTrie returns a new SuffixTrie.
func NewSuffixTrie[T any]() *SuffixTrie[T] {
	return &SuffixTrie[T]{}
}

// String returns format trie in a friendly.
func (t *SuffixTrie[T]) String() string {
	return t.mapping.String()
}

// All returns an iterator over the keys and values in the trie, in ascending
// order of the reversed keys, so keys that share a suffix are adjacent. It has
// the type of iter.Seq2[[]byte, T], so from Go 1.23 it can be ranged over, and
// the loop can stop early. The key is a reused buffer, valid only until the
// next iteration; copy it to keep it.
func (t *SuffixTrie[T]) All() func(yield func(k []byte, v T) bool) {
	return func(yield func(k []byte, v T) bool) {
		buf := make([]byte, t.depth)
		t.mapping.walk(buf, len(buf), yield)
	}
}

// Put sets the val in the trie for a key; the key is copied, an empty key is rejected.
func (t *SuffixTrie[T]) Put(key []byte, val T) (finish bool) {
	if len(key) == 0 {
		return false
	}
	if t.mapping.store == nil {
		t.mapping.store = &t.store
	}
	if t.mapping.put(key, val) {
		t.size++
	}
	if t.depth < len(key) {
		t.depth = len(key)
	}
	return true
}

// Mapping gets the SuffixMapping for get only.
func (t *SuffixTrie[T]) Mapping() (m *SuffixMapping[T]) {
	return &t.mapping
}

// Get returns the val of the longest stored key that is a suffix of key.
// current is the SuffixMapping holding the node where that stored key ends,
// and finish reports whether any stored key matched; if none did, val is
// the zero value and current is nil.
func (t *SuffixTrie[T]) Get(key []byte) (val T, current *SuffixMapping[T], finish bool) {
	return t.mapping.Get(key)
}

// Size returns the size of the trie.
func (t *SuffixTrie[T]) Size() int {
	return t.size
}

// Depth returns the depth of the trie.
func (t *SuffixTrie[T]) Depth() int {
	return t.depth
}
