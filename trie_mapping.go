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
	// store holds the zips of the nodes and the mappings below; it is nil
	// only in the root of a trie nothing has been put in.
	store *store[Mapping[T]]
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
		m.nodeString(w, v, append(key, c), deep+1)
		return true
	})
	if len(m.nodes) == 0 {
		deepin(w, deep)
		fmt.Fprintf(w, "nil\n")
	}
}

// nodeString writes n, a child of m, whose key up to its zip is key.
func (m *Mapping[T]) nodeString(w io.Writer, n *node[T], key []byte, deep int) {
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
	if below := m.below(n); below != nil {
		fmt.Fprintf(w, "mapping:\n")
		below.deepString(w, key, deep+1)
	} else {
		fmt.Fprintf(w, "mapping: <empty>\n")
	}
}

// zip returns the bytes n, a child of m, compresses.
func (m *Mapping[T]) zip(n *node[T]) []byte {
	return m.store.bytes[n.zip : n.zip+uint64(n.zipLen)]
}

// below returns the mapping holding the children of n, a child of m, or nil if it has none.
func (m *Mapping[T]) below(n *node[T]) *Mapping[T] {
	if n.mapping == 0 {
		return nil
	}
	return m.store.mappings.at(n.mapping)
}

// newMapping adds an empty mapping to the store of m, and returns its number and the mapping.
func (m *Mapping[T]) newMapping() (uint32, *Mapping[T]) {
	i, nm := m.store.mappings.add()
	nm.store = m.store
	return i, nm
}

// walk calls f, in ascending key order, for every key under m with buf prepended,
// until f returns false, and reports whether it visited every key.
func (m *Mapping[T]) walk(buf []byte, f func(k []byte, v T) bool) bool {
	return m.each(func(c byte, v *node[T]) bool {
		tmp := buf
		tmp = append(tmp, c)
		tmp = append(tmp, m.zip(v)...)

		if v.has && !f(tmp, v.data) {
			return false
		}

		below := m.below(v)
		return below == nil || below.walk(tmp, f)
	})
}

func (m *Mapping[T]) put(key []byte, val T) (added bool) {
	if len(key) == 0 {
		return false
	}

	car := key[0]
	cdr := key[1:]

	child := m.child(car)
	if child == nil {
		m.setChild(car, m.leaf(cdr, val))
		return true
	}

	if child.zipLen != 0 {
		same := commonPrefix(m.zip(child), cdr)
		m.split(child, same)
		cdr = cdr[same:]
	}

	if len(cdr) == 0 {
		added = !child.has
		child.data = val
		child.has = true
		return added
	}

	var below *Mapping[T]
	if child.mapping == 0 {
		child.mapping, below = m.newMapping()
	} else {
		below = m.below(child)
	}
	return below.put(cdr, val)
}

// leaf returns a new child of m that holds val and compresses zip; if zip is
// longer than a node can compress, the rest continues in a chain below it.
func (m *Mapping[T]) leaf(zip []byte, val T) node[T] {
	if len(zip) <= maxZip {
		return node[T]{zip: m.store.addBytes(zip), zipLen: uint16(len(zip)), has: true, data: val}
	}
	i, below := m.newMapping()
	below.setChild(zip[maxZip], below.leaf(zip[maxZip+1:], val))
	return node[T]{zip: m.store.addBytes(zip[:maxZip]), zipLen: maxZip, mapping: i}
}

// split keeps the first off bytes of the zip of n, a child of m, in n and
// moves the bytes after them, with the data and children of n, to a new
// child of n.
func (m *Mapping[T]) split(n *node[T], off int) {
	if int(n.zipLen) <= off {
		return
	}
	at := n.zip + uint64(off)

	i, below := m.newMapping()
	// Room for the moved child and the one put usually adds next to it.
	below.grow(2)
	below.setChild(m.store.bytes[at], node[T]{
		zip:     at + 1,
		zipLen:  n.zipLen - uint16(off) - 1,
		mapping: n.mapping,
		has:     n.has,
		data:    n.data,
	})
	*n = node[T]{zip: n.zip, zipLen: uint16(off), mapping: i}
}

// Get returns the val of the longest stored key that is a prefix of key.
// current is the Mapping holding the node where that stored key ends,
// and finish reports whether any stored key matched; if none did, val is
// the zero value and current is nil.
func (m *Mapping[T]) Get(key []byte) (val T, current *Mapping[T], finish bool) {
	// Every mapping below m shares its store.
	s := m.store
	for len(key) != 0 {
		child := m.child(key[0])
		if child == nil {
			break
		}
		key = key[1:]
		if child.zipLen != 0 {
			zip := s.bytes[child.zip : child.zip+uint64(child.zipLen)]
			if !bytes.HasPrefix(key, zip) {
				break
			}
			key = key[len(zip):]
		}
		if child.has {
			val, current, finish = child.data, m, true
		}
		if child.mapping == 0 {
			break
		}
		m = s.mappings.at(child.mapping)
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
