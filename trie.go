package trie

// Trie is a trie tree implementation.
type Trie[T any] struct {
	root  mapping[T]
	depth int
	size  int
	// store holds the bytes the nodes compress and the mappings below the root.
	store store[mapping[T]]
}

// NewTrie returns a new Trie.
func NewTrie[T any]() *Trie[T] {
	return &Trie[T]{}
}

// String returns format trie in a friendly.
func (t *Trie[T]) String() string {
	return t.root.String()
}

// Keys returns all keys of the trie, in ascending order; each key is a copy the caller may keep.
//
// Deprecated: Use All, which can stop early and does not copy keys;
// copy a key from All to keep it past its iteration.
func (t *Trie[T]) Keys() [][]byte {
	out := make([][]byte, 0, t.size)
	t.Walk(func(k []byte, v T) {
		n := make([]byte, len(k))
		copy(n, k)
		out = append(out, n)
	})
	return out
}

// Walk calls f sequentially for each key and value present in the trie, in ascending key order; k is a reused buffer valid only during the call.
//
// Deprecated: Use All, which visits the same keys and values in the same order and can stop early.
func (t *Trie[T]) Walk(f func(k []byte, v T)) {
	buf := make([]byte, 0, t.depth)
	t.root.walk(buf, func(k []byte, v T) bool {
		f(k, v)
		return true
	})
}

// All returns an iterator over the keys and values in the trie, in ascending
// key order. It has the type of iter.Seq2[[]byte, T], so from Go 1.23 it can
// be ranged over, and the loop can stop early. The key is a reused buffer,
// valid only until the next iteration; copy it to keep it.
func (t *Trie[T]) All() func(yield func(k []byte, v T) bool) {
	return func(yield func(k []byte, v T) bool) {
		buf := make([]byte, 0, t.depth)
		t.root.walk(buf, yield)
	}
}

// Put sets the val in the trie for a key; the key is copied, an empty key is rejected.
func (t *Trie[T]) Put(key []byte, val T) (finish bool) {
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

// Get returns the val of the longest stored key that is a prefix of key, and
// its length n, so that key[:n] is that stored key; ok reports whether any
// stored key matched, and if none did, val is the zero value and n is 0.
func (t *Trie[T]) Get(key []byte) (val T, n int, ok bool) {
	return t.root.get(key)
}

// Size returns the size of the trie.
func (t *Trie[T]) Size() int {
	return t.size
}

// Depth returns the depth of the trie.
func (t *Trie[T]) Depth() int {
	return t.depth
}
