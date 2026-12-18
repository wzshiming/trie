package trie

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// mapping is the children of a node of a Trie, or those of its root, with the
// store they are in. It is passed by value, and one with nil children stands
// for no mapping.
type mapping[T any] struct {
	*children[node[T]]
	// store holds the children, the nodes they are, their zips and the
	// mappings below.
	store *store[node[T]]
}

func (m mapping[T]) String() string {
	var buf strings.Builder
	buf.WriteString("\n")
	m.deepString(&buf, nil, 1)
	return buf.String()
}

func (m mapping[T]) deepString(w io.Writer, key []byte, deep int) {
	m.each(m.store, func(c byte, v *node[T]) bool {
		deepin(w, deep)
		fmt.Fprintf(w, "[%d] %q:\n", c, []byte{c})
		m.nodeString(w, v, append(key, c), deep+1)
		return true
	})
	if m.len == 0 {
		deepin(w, deep)
		fmt.Fprintf(w, "nil\n")
	}
}

// nodeString writes n, a child of m, whose key up to its zip is key.
func (m mapping[T]) nodeString(w io.Writer, n *node[T], key []byte, deep int) {
	zip := m.zip(n)
	key = append(key, zip...)
	deepin(w, deep)
	fmt.Fprintf(w, "key:  %v %q\n", key, key)
	deepin(w, deep)
	fmt.Fprintf(w, "zip:  %v %q\n", zip, zip)
	deepin(w, deep)
	if n.has {
		fmt.Fprintf(w, "data: %v\n", n.data)
	} else {
		fmt.Fprintf(w, "data: <empty>\n")
	}
	deepin(w, deep)
	if below := m.below(n); below.children != nil {
		fmt.Fprintf(w, "mapping:\n")
		below.deepString(w, key, deep+1)
	} else {
		fmt.Fprintf(w, "mapping: <empty>\n")
	}
}

// zip returns the bytes n, a child of m, compresses.
func (m mapping[T]) zip(n *node[T]) []byte {
	return m.store.bytes[n.zip : n.zip+uint64(n.zipLen)]
}

// below returns the mapping holding the children of n, a child of m, or one
// with nil children if it has none.
func (m mapping[T]) below(n *node[T]) mapping[T] {
	if n.mapping == 0 {
		return mapping[T]{}
	}
	return mapping[T]{m.store.mappings.at(n.mapping), m.store}
}

// newMapping adds an empty mapping to the store of m, and returns its number and the mapping.
func (m mapping[T]) newMapping() (uint32, mapping[T]) {
	i, ch := m.store.mappings.add()
	return i, mapping[T]{ch, m.store}
}

// walk calls f, in ascending key order, for every key under m with buf prepended,
// until f returns false, and reports whether it visited every key.
func (m mapping[T]) walk(buf []byte, f func(k []byte, v T) bool) bool {
	return m.each(m.store, func(c byte, v *node[T]) bool {
		tmp := buf
		tmp = append(tmp, c)
		tmp = append(tmp, m.zip(v)...)

		if v.has && !f(tmp, v.data) {
			return false
		}

		below := m.below(v)
		return below.children == nil || below.walk(tmp, f)
	})
}

// walkPrefix is walk for the keys under m that start with prefix alone.
func (m mapping[T]) walkPrefix(buf, prefix []byte, f func(k []byte, v T) bool) bool {
	for len(prefix) != 0 {
		child := m.child(m.store, prefix[0])
		if child == nil {
			return true
		}
		zip, rest := m.zip(child), prefix[1:]
		buf = append(buf, prefix[0])
		buf = append(buf, zip...)
		if len(rest) <= len(zip) {
			// The prefix ends in the zip, if they agree: every key from
			// this child on starts with it, and no other does.
			if !bytes.HasPrefix(zip, rest) {
				return true
			}
			if child.has && !f(buf, child.data) {
				return false
			}
			below := m.below(child)
			return below.children == nil || below.walk(buf, f)
		}
		if !bytes.HasPrefix(rest, zip) {
			return true
		}
		prefix = rest[len(zip):]
		if m = m.below(child); m.children == nil {
			return true
		}
	}
	return m.walk(buf, f)
}

func (m mapping[T]) put(key []byte, val T) (added bool) {
	if len(key) == 0 {
		return false
	}

	car := key[0]
	cdr := key[1:]

	child := m.child(m.store, car)
	if child == nil {
		m.setChild(m.store, car, m.leaf(cdr, val))
		return true
	}

	if child.zipLen != 0 {
		same := commonPrefix(m.zip(child), cdr)
		if same < int(child.zipLen) {
			// Splitting may move the nodes.
			m.split(car, same)
			child = m.child(m.store, car)
		}
		cdr = cdr[same:]
	}

	if len(cdr) == 0 {
		added = !child.has
		child.data = val
		child.has = true
		return added
	}

	var below mapping[T]
	if child.mapping == 0 {
		child.mapping, below = m.newMapping()
	} else {
		below = m.below(child)
	}
	return below.put(cdr, val)
}

// delete removes key, which is not empty, from under m, and returns its
// value and whether it was there.
func (m mapping[T]) delete(key []byte) (val T, ok bool) {
	car := key[0]
	cdr := key[1:]

	child := m.child(m.store, car)
	if child == nil {
		return val, false
	}
	zip := m.zip(child)
	if !bytes.HasPrefix(cdr, zip) {
		return val, false
	}
	cdr = cdr[len(zip):]

	if len(cdr) == 0 {
		if !child.has {
			return val, false
		}
		val = child.data
		var zero T
		child.has, child.data = false, zero
	} else {
		below := m.below(child)
		if below.children == nil {
			return val, false
		}
		if val, ok = below.delete(cdr); !ok {
			return val, false
		}
	}
	tidy(m.store, m.children, car, false)
	return val, true
}

// leaf returns a new child of m that holds val and compresses zip; if zip is
// longer than a node can compress, the rest continues in a chain below it.
func (m mapping[T]) leaf(zip []byte, val T) node[T] {
	if len(zip) <= maxZip {
		return node[T]{zip: m.store.addBytes(zip), zipLen: uint16(len(zip)), has: true, data: val}
	}
	i, below := m.newMapping()
	below.setChild(m.store, zip[maxZip], below.leaf(zip[maxZip+1:], val))
	return node[T]{zip: m.store.addBytes(zip[:maxZip]), zipLen: maxZip, mapping: i}
}

// split keeps the first off bytes of the zip of n, the child of m for c, in
// n and moves the bytes after them, with the data and children of n, to a
// new child of n. It may move the nodes: a pointer to one is not valid after it.
func (m mapping[T]) split(c byte, off int) {
	if int(m.child(m.store, c).zipLen) <= off {
		return
	}
	// Room for the moved child and the one put usually adds next to it.
	// Making it may move the nodes, so n is looked up after.
	i, below := m.newMapping()
	below.grow(m.store, 2)
	n := m.child(m.store, c)
	at := n.zip + uint64(off)
	below.setChild(m.store, m.store.bytes[at], node[T]{
		zip:     at + 1,
		zipLen:  n.zipLen - uint16(off) - 1,
		mapping: n.mapping,
		has:     n.has,
		data:    n.data,
	})
	*n = node[T]{zip: n.zip, zipLen: uint16(off), mapping: i}
	m.store.dead++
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
