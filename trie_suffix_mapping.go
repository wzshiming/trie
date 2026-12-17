package trie

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// SuffixMapping is a getter of the suffix trie.
//
// It is the mirror image of Mapping: a child is keyed by the last byte of
// what is left of a key, and holds the bytes before that one.
type SuffixMapping[T any] struct {
	children[suffixNode[T]]
}

func (m *SuffixMapping[T]) String() string {
	var buf strings.Builder
	buf.WriteString("\n")
	m.deepString(&buf, nil, 1)
	return buf.String()
}

func (m *SuffixMapping[T]) deepString(w io.Writer, key []byte, deep int) {
	m.each(func(c byte, v *suffixNode[T]) bool {
		deepin(w, deep)
		fmt.Fprintf(w, "[%d] %q:\n", c, []byte{c})
		v.deepString(w, append([]byte{c}, key...), deep+1)
		return true
	})
	if len(m.nodes) == 0 {
		deepin(w, deep)
		fmt.Fprintf(w, "nil\n")
	}
}

// walk calls f, in ascending order of the reversed keys, for every key under m
// with buf[off:] appended, until f returns false, and reports whether it visited
// every key. The keys are written into buf, which needs room for them before off.
func (m *SuffixMapping[T]) walk(buf []byte, off int, f func(k []byte, v T) bool) bool {
	return m.each(func(c byte, v *suffixNode[T]) bool {
		tmp := off - 1
		buf[tmp] = c
		if len(v.zip) != 0 {
			tmp -= len(v.zip)
			copy(buf[tmp:], v.zip)
		}

		if v.has && !f(buf[tmp:], v.data) {
			return false
		}

		return v.mapping == nil || v.mapping.walk(buf, tmp, f)
	})
}

func (m *SuffixMapping[T]) put(key []byte, val T, arena *trieArena[SuffixMapping[T]]) (added bool) {
	if len(key) == 0 {
		return false
	}

	last := len(key) - 1
	car := key[last]
	cdr := key[:last]

	child := m.child(car)
	if child == nil {
		m.setChild(car, suffixNode[T]{
			zip:  arena.bytes.clone(cdr),
			data: val,
			has:  true,
		})
		return true
	}

	if len(child.zip) != 0 {
		same := commonSuffix(child.zip, cdr)
		child.split(same, &arena.mappings)
		cdr = cdr[:len(cdr)-same]
	}

	if len(cdr) == 0 {
		added = !child.has
		child.data = val
		child.has = true
		return added
	}

	if child.mapping == nil {
		child.mapping = arena.mappings.new()
	}
	return child.mapping.put(cdr, val, arena)
}

// Get returns the val of the longest stored key that is a suffix of key.
// current is the SuffixMapping holding the node where that stored key ends,
// and finish reports whether any stored key matched; if none did, val is
// the zero value and current is nil.
func (m *SuffixMapping[T]) Get(key []byte) (val T, current *SuffixMapping[T], finish bool) {
	for len(key) != 0 {
		last := len(key) - 1
		child := m.child(key[last])
		if child == nil || !bytes.HasSuffix(key[:last], child.zip) {
			break
		}
		key = key[:last-len(child.zip)]
		if child.has {
			val, current, finish = child.data, m, true
		}
		if child.mapping == nil {
			break
		}
		m = child.mapping
	}
	return val, current, finish
}

// commonSuffix returns the length of the longest common suffix of a and b.
func commonSuffix(a, b []byte) int {
	if len(a) > len(b) {
		a = a[len(a)-len(b):]
	}
	b = b[len(b)-len(a):]
	for i := len(a) - 1; i >= 0; i-- {
		if a[i] != b[i] {
			return len(a) - 1 - i
		}
	}
	return len(a)
}
