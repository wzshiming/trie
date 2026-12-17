package trie

// SuffixTrie is a suffix trie tree implementation, the mirror image of Trie:
// it matches keys from their end, so Get returns the val of the longest stored
// key that is a suffix of the lookup key.
//
// It follows the same concurrency rules as Trie: Put is not safe to run
// concurrently with any other operation, the read-only ones may run concurrently.
type SuffixTrie[T any] struct {
	root  suffixMapping[T]
	depth int
	size  int
	// store holds the bytes the nodes compress and the mappings below the root.
	store store[suffixMapping[T]]
}

// NewSuffixTrie returns a new SuffixTrie.
func NewSuffixTrie[T any]() *SuffixTrie[T] {
	return &SuffixTrie[T]{}
}

// String returns format trie in a friendly.
func (t *SuffixTrie[T]) String() string {
	return t.root.String()
}

// All returns an iterator over the keys and values in the trie, in ascending
// order of the reversed keys, so keys that share a suffix are adjacent. It has
// the type of iter.Seq2[[]byte, T], so from Go 1.23 it can be ranged over, and
// the loop can stop early. The key is a reused buffer, valid only until the
// next iteration; copy it to keep it.
func (t *SuffixTrie[T]) All() func(yield func(k []byte, v T) bool) {
	return func(yield func(k []byte, v T) bool) {
		buf := make([]byte, t.depth)
		t.root.walk(buf, len(buf), yield)
	}
}

// Put sets the val in the trie for a key; the key is copied, an empty key is rejected.
func (t *SuffixTrie[T]) Put(key []byte, val T) (finish bool) {
	if len(key) == 0 {
		return false
	}
	if t.root.store == nil {
		t.root.store = &t.store
	}
	if t.root.put(key, val) {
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
	return t.root.get(key)
}

// Size returns the size of the trie.
func (t *SuffixTrie[T]) Size() int {
	return t.size
}

// Depth returns the depth of the trie.
func (t *SuffixTrie[T]) Depth() int {
	return t.depth
}
