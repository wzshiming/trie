package trie

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// Mapping is a getter of the trie.
type Mapping[T any] struct {
	children[node[T]]
}

func (m *Mapping[T]) String() string {
	var buf strings.Builder
	buf.WriteString("\n")
	m.deepString(&buf, nil, 1)
	return buf.String()
}

func (m *Mapping[T]) deepString(w io.Writer, key []byte, deep int) {
	m.each(func(c byte, v *node[T]) bool {
		deepin(w, deep)
		fmt.Fprintf(w, "[%d] %q:\n", c, []byte{c})
		v.deepString(w, append(key, c), deep+1)
		return true
	})
	if len(m.nodes) == 0 {
		deepin(w, deep)
		fmt.Fprintf(w, "nil\n")
	}
}

// walk calls f, in ascending key order, for every key under m with buf prepended,
// until f returns false, and reports whether it visited every key.
func (m *Mapping[T]) walk(buf []byte, f func(k []byte, v T) bool) bool {
	return m.each(func(c byte, v *node[T]) bool {
		tmp := buf
		tmp = append(tmp, c)
		if len(v.zip) != 0 {
			tmp = append(tmp, v.zip...)
		}

		if v.has && !f(tmp, v.data) {
			return false
		}

		return v.mapping == nil || v.mapping.walk(tmp, f)
	})
}

func (m *Mapping[T]) put(key []byte, val T, arena *trieArena[Mapping[T]]) (added bool) {
	if len(key) == 0 {
		return false
	}

	car := key[0]
	cdr := key[1:]

	child := m.child(car)
	if child == nil {
		m.setChild(car, node[T]{
			zip:  arena.bytes.clone(cdr),
			data: val,
			has:  true,
		})
		return true
	}

	if len(child.zip) != 0 {
		same := commonPrefix(child.zip, cdr)
		child.split(same, &arena.mappings)
		cdr = cdr[same:]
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

// Get returns the val of the longest stored key that is a prefix of key.
// current is the Mapping holding the node where that stored key ends,
// and finish reports whether any stored key matched; if none did, val is
// the zero value and current is nil.
func (m *Mapping[T]) Get(key []byte) (val T, current *Mapping[T], finish bool) {
	for len(key) != 0 {
		child := m.child(key[0])
		if child == nil || !bytes.HasPrefix(key[1:], child.zip) {
			break
		}
		key = key[1+len(child.zip):]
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

// commonPrefix returns the length of the longest common prefix of a and b.
func commonPrefix(a, b []byte) int {
	if len(a) > len(b) {
		a = a[:len(b)]
	}
	for i, c := range a {
		if c != b[i] {
			return i
		}
	}
	return len(a)
}

func deepin(w io.Writer, deep int) {
	for i := 0; i != deep; i++ {
		fmt.Fprint(w, "-")
	}
}
