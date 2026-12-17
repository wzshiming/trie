package trie

// SuffixTrie is a trie tree that matches keys from their end:
// Get returns the val of the longest stored key that is a suffix of the lookup key.
//
// It follows the same concurrency rules as Trie: Put is not safe to run
// concurrently with any other operation, the read-only ones may run concurrently.
type SuffixTrie[T any] struct {
	// mapping holds every key reversed, so the last byte of a key is looked up first.
	mapping Mapping[T]
	depth   int
	size    int
}

// NewSuffixTrie returns a new SuffixTrie.
func NewSuffixTrie[T any]() *SuffixTrie[T] {
	return &SuffixTrie[T]{}
}

// String returns format trie in a friendly; keys are shown reversed, as they are stored.
func (t *SuffixTrie[T]) String() string {
	return t.mapping.String()
}

// Put sets the val in the trie for a key; the key is copied, an empty key is rejected.
func (t *SuffixTrie[T]) Put(key []byte, val T) (finish bool) {
	if len(key) == 0 {
		return false
	}
	if t.mapping.putSuffix(key, val) {
		t.size++
	}
	if t.depth < len(key) {
		t.depth = len(key)
	}
	return true
}

// Get returns the val of the longest stored key that is a suffix of key.
// finish reports whether any stored key matched; if none did, val is the zero value.
func (t *SuffixTrie[T]) Get(key []byte) (val T, finish bool) {
	return t.mapping.getSuffix(key)
}

// All returns an iterator over the keys and values in the trie, in ascending
// order of the reversed keys, so keys that share a suffix are adjacent. It has
// the type of iter.Seq2[[]byte, T], so from Go 1.23 it can be ranged over, and
// the loop can stop early. The key is a reused buffer, valid only until the
// next iteration; copy it to keep it.
func (t *SuffixTrie[T]) All() func(yield func(k []byte, v T) bool) {
	return func(yield func(k []byte, v T) bool) {
		buf := make([]byte, t.depth)
		t.mapping.walkSuffix(buf, len(buf), yield)
	}
}

// Size returns the size of the trie.
func (t *SuffixTrie[T]) Size() int {
	return t.size
}

// Depth returns the depth of the trie.
func (t *SuffixTrie[T]) Depth() int {
	return t.depth
}

// putSuffix is put reading key from its last byte to its first,
// so m holds the reverse of key.
func (m *Mapping[T]) putSuffix(key []byte, val T) (added bool) {
	if len(key) == 0 {
		return false
	}

	last := len(key) - 1
	car := key[last]
	cdr := key[:last]

	child := m.child(car)
	if child == nil {
		m.setChild(car, &node[T]{
			zip:  appendReversed(nil, cdr),
			data: val,
			has:  true,
		})
		return true
	}

	if len(child.zip) != 0 {
		diff := bytesDiffReversed(child.zip, cdr)
		if diff == -1 {
			cdr = nil
		} else {
			child.split(diff)
			cdr = cdr[:len(cdr)-diff]
		}
	}

	if len(cdr) == 0 {
		added = !child.has
		child.data = val
		child.has = true
		return added
	}

	if child.mapping == nil {
		child.mapping = &Mapping[T]{}
	}
	return child.mapping.putSuffix(cdr, val)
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

// walkSuffix is walk for a mapping of reversed keys: it writes each key backwards
// from buf[off], so f gets the key in its original order with buf[off:] appended.
// buf must have room before off for the longest key under m.
func (m *Mapping[T]) walkSuffix(buf []byte, off int, f func(k []byte, v T) bool) bool {
	return m.each(func(c byte, v *node[T]) bool {
		i := off - 1
		buf[i] = c
		for _, z := range v.zip {
			i--
			buf[i] = z
		}

		if v.has && !f(buf[i:], v.data) {
			return false
		}

		return v.mapping == nil || v.mapping.walkSuffix(buf, i, f)
	})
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

// bytesDiffReversed is bytesDiff of a and the reverse of b.
func bytesDiffReversed(a, b []byte) int {
	min := len(a)
	max := len(b)
	if min > max {
		min, max = max, min
	}
	last := len(b) - 1
	for i := 0; i != min; i++ {
		if a[i] != b[last-i] {
			return i
		}
	}
	if min == max {
		return -1
	}
	return min
}

// appendReversed appends the bytes of s to dst in reverse order.
func appendReversed(dst, s []byte) []byte {
	if len(s) == 0 {
		return dst
	}
	n := len(dst)
	dst = append(dst, s...)
	for i, j := n, len(dst)-1; i < j; i, j = i+1, j-1 {
		dst[i], dst[j] = dst[j], dst[i]
	}
	return dst
}
