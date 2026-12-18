package trie

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// suffixMapping is the children of a node of a SuffixTrie, or those of its
// root, with the store they are in. It is the mirror image of mapping: a
// child is keyed by the last byte of what is left of a key, and compresses
// the bytes before that one.
type suffixMapping[T any] struct {
	*children[node[T]]
	// store holds the children, the nodes they are, their zips and the
	// mappings below.
	store *store[node[T]]
}

func (m suffixMapping[T]) String() string {
	var buf strings.Builder
	buf.WriteString("\n")
	m.deepString(&buf, nil, 1)
	return buf.String()
}

func (m suffixMapping[T]) deepString(w io.Writer, key []byte, deep int) {
	m.each(m.store, func(c byte, v *node[T]) bool {
		deepin(w, deep)
		fmt.Fprintf(w, "[%d] %q:\n", c, []byte{c})
		m.nodeString(w, v, append([]byte{c}, key...), deep+1)
		return true
	})
	if m.len == 0 {
		deepin(w, deep)
		fmt.Fprintf(w, "nil\n")
	}
}

// nodeString writes n, a child of m, whose key after its zip is key.
func (m suffixMapping[T]) nodeString(w io.Writer, n *node[T], key []byte, deep int) {
	zip := m.zip(n)
	key = append(append([]byte(nil), zip...), key...)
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
func (m suffixMapping[T]) zip(n *node[T]) []byte {
	return m.store.bytes[n.zip : n.zip+uint64(n.zipLen)]
}

// below returns the mapping holding the children of n, a child of m, or one
// with nil children if it has none.
func (m suffixMapping[T]) below(n *node[T]) suffixMapping[T] {
	if n.mapping == 0 {
		return suffixMapping[T]{}
	}
	return suffixMapping[T]{m.store.mappings.at(n.mapping), m.store}
}

// newMapping adds an empty mapping to the store of m, and returns its number and the mapping.
func (m suffixMapping[T]) newMapping() (uint32, suffixMapping[T]) {
	i, ch := m.store.mappings.add()
	return i, suffixMapping[T]{ch, m.store}
}

// walk calls f, in ascending order of the reversed keys, for every key under m
// with buf[off:] appended, until f returns false, and reports whether it visited
// every key. The keys are written into buf, which needs room for them before off.
func (m suffixMapping[T]) walk(buf []byte, off int, f func(k []byte, v T) bool) bool {
	return m.each(m.store, func(c byte, v *node[T]) bool {
		tmp := off - 1
		buf[tmp] = c
		zip := m.zip(v)
		tmp -= len(zip)
		copy(buf[tmp:], zip)

		if v.has && !f(buf[tmp:], v.data) {
			return false
		}

		below := m.below(v)
		return below.children == nil || below.walk(buf, tmp, f)
	})
}

// walkSuffix is walk for the keys under m that end with suffix alone.
func (m suffixMapping[T]) walkSuffix(buf []byte, off int, suffix []byte, f func(k []byte, v T) bool) bool {
	for len(suffix) != 0 {
		last := len(suffix) - 1
		child := m.child(m.store, suffix[last])
		if child == nil {
			return true
		}
		zip, rest := m.zip(child), suffix[:last]
		off--
		buf[off] = suffix[last]
		off -= len(zip)
		copy(buf[off:], zip)
		if len(rest) <= len(zip) {
			// The suffix starts in the zip, if they agree: every key from
			// this child on ends with it, and no other does.
			if !bytes.HasSuffix(zip, rest) {
				return true
			}
			if child.has && !f(buf[off:], child.data) {
				return false
			}
			below := m.below(child)
			return below.children == nil || below.walk(buf, off, f)
		}
		if !bytes.HasSuffix(rest, zip) {
			return true
		}
		suffix = rest[:len(rest)-len(zip)]
		if m = m.below(child); m.children == nil {
			return true
		}
	}
	return m.walk(buf, off, f)
}

func (m suffixMapping[T]) put(key []byte, val T) (added bool) {
	if len(key) == 0 {
		return false
	}

	last := len(key) - 1
	car := key[last]
	cdr := key[:last]

	child := m.child(m.store, car)
	if child == nil {
		m.setChild(m.store, car, m.leaf(cdr, val))
		return true
	}

	if child.zipLen != 0 {
		same := commonSuffix(m.zip(child), cdr)
		if same < int(child.zipLen) {
			// Splitting may move the nodes.
			m.split(car, same)
			child = m.child(m.store, car)
		}
		cdr = cdr[:len(cdr)-same]
	}

	if len(cdr) == 0 {
		added = !child.has
		child.data = val
		child.has = true
		return added
	}

	var below suffixMapping[T]
	if child.mapping == 0 {
		child.mapping, below = m.newMapping()
	} else {
		below = m.below(child)
	}
	return below.put(cdr, val)
}

// delete removes key, which is not empty, from under m, and returns its
// value and whether it was there.
func (m suffixMapping[T]) delete(key []byte) (val T, ok bool) {
	last := len(key) - 1
	car := key[last]
	cdr := key[:last]

	child := m.child(m.store, car)
	if child == nil {
		return val, false
	}
	zip := m.zip(child)
	if !bytes.HasSuffix(cdr, zip) {
		return val, false
	}
	cdr = cdr[:len(cdr)-len(zip)]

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
	tidy(m.store, m.children, car, true)
	return val, true
}

// leaf returns a new child of m that holds val and compresses zip; if zip is
// longer than a node can compress, the rest continues in a chain below it.
func (m suffixMapping[T]) leaf(zip []byte, val T) node[T] {
	if len(zip) <= maxZip {
		return node[T]{zip: m.store.addBytes(zip), zipLen: uint16(len(zip)), has: true, data: val}
	}
	end := len(zip) - maxZip
	i, below := m.newMapping()
	below.setChild(m.store, zip[end-1], below.leaf(zip[:end-1], val))
	return node[T]{zip: m.store.addBytes(zip[end:]), zipLen: maxZip, mapping: i}
}

// split keeps the last off bytes of the zip of n, the child of m for c, in n
// and moves the bytes before them, with the data and children of n, to a new
// child of n. It may move the nodes: a pointer to one is not valid after it.
func (m suffixMapping[T]) split(c byte, off int) {
	if int(m.child(m.store, c).zipLen) <= off {
		return
	}
	// Room for the moved child and the one put usually adds next to it.
	// Making it may move the nodes, so n is looked up after.
	i, below := m.newMapping()
	below.grow(m.store, 2)
	n := m.child(m.store, c)
	end := n.zipLen - uint16(off)
	below.setChild(m.store, m.store.bytes[n.zip+uint64(end)-1], node[T]{
		zip:     n.zip,
		zipLen:  end - 1,
		mapping: n.mapping,
		has:     n.has,
		data:    n.data,
	})
	*n = node[T]{zip: n.zip + uint64(end), zipLen: uint16(off), mapping: i}
	m.store.dead++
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
