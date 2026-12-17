package trie

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// suffixMapping holds the children of a node of a SuffixTrie, or those of its
// root. It is the mirror image of mapping: a child is keyed by the last byte
// of what is left of a key, and compresses the bytes before that one.
type suffixMapping[T any] struct {
	children[node[T]]
	// store holds the zips of the nodes and the mappings below; it is nil
	// only in the root of a trie nothing has been put in.
	store *store[suffixMapping[T]]
}

func (m *suffixMapping[T]) String() string {
	var buf strings.Builder
	buf.WriteString("\n")
	m.deepString(&buf, nil, 1)
	return buf.String()
}

func (m *suffixMapping[T]) deepString(w io.Writer, key []byte, deep int) {
	m.each(func(c byte, v *node[T]) bool {
		deepin(w, deep)
		fmt.Fprintf(w, "[%d] %q:\n", c, []byte{c})
		m.nodeString(w, v, append([]byte{c}, key...), deep+1)
		return true
	})
	if len(m.nodes) == 0 {
		deepin(w, deep)
		fmt.Fprintf(w, "nil\n")
	}
}

// nodeString writes n, a child of m, whose key after its zip is key.
func (m *suffixMapping[T]) nodeString(w io.Writer, n *node[T], key []byte, deep int) {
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
	if below := m.below(n); below != nil {
		fmt.Fprintf(w, "mapping:\n")
		below.deepString(w, key, deep+1)
	} else {
		fmt.Fprintf(w, "mapping: <empty>\n")
	}
}

// zip returns the bytes n, a child of m, compresses.
func (m *suffixMapping[T]) zip(n *node[T]) []byte {
	return m.store.bytes[n.zip : n.zip+uint64(n.zipLen)]
}

// below returns the mapping holding the children of n, a child of m, or nil if it has none.
func (m *suffixMapping[T]) below(n *node[T]) *suffixMapping[T] {
	if n.mapping == 0 {
		return nil
	}
	return m.store.mappings.at(n.mapping)
}

// newMapping adds an empty mapping to the store of m, and returns its number and the mapping.
func (m *suffixMapping[T]) newMapping() (uint32, *suffixMapping[T]) {
	i, nm := m.store.mappings.add()
	nm.store = m.store
	return i, nm
}

// walk calls f, in ascending order of the reversed keys, for every key under m
// with buf[off:] appended, until f returns false, and reports whether it visited
// every key. The keys are written into buf, which needs room for them before off.
func (m *suffixMapping[T]) walk(buf []byte, off int, f func(k []byte, v T) bool) bool {
	return m.each(func(c byte, v *node[T]) bool {
		tmp := off - 1
		buf[tmp] = c
		zip := m.zip(v)
		tmp -= len(zip)
		copy(buf[tmp:], zip)

		if v.has && !f(buf[tmp:], v.data) {
			return false
		}

		below := m.below(v)
		return below == nil || below.walk(buf, tmp, f)
	})
}

func (m *suffixMapping[T]) put(key []byte, val T) (added bool) {
	if len(key) == 0 {
		return false
	}

	last := len(key) - 1
	car := key[last]
	cdr := key[:last]

	child := m.child(car)
	if child == nil {
		m.setChild(car, m.leaf(cdr, val))
		return true
	}

	if child.zipLen != 0 {
		same := commonSuffix(m.zip(child), cdr)
		m.split(child, same)
		cdr = cdr[:len(cdr)-same]
	}

	if len(cdr) == 0 {
		added = !child.has
		child.data = val
		child.has = true
		return added
	}

	var below *suffixMapping[T]
	if child.mapping == 0 {
		child.mapping, below = m.newMapping()
	} else {
		below = m.below(child)
	}
	return below.put(cdr, val)
}

// leaf returns a new child of m that holds val and compresses zip; if zip is
// longer than a node can compress, the rest continues in a chain below it.
func (m *suffixMapping[T]) leaf(zip []byte, val T) node[T] {
	if len(zip) <= maxZip {
		return node[T]{zip: m.store.addBytes(zip), zipLen: uint16(len(zip)), has: true, data: val}
	}
	end := len(zip) - maxZip
	i, below := m.newMapping()
	below.setChild(zip[end-1], below.leaf(zip[:end-1], val))
	return node[T]{zip: m.store.addBytes(zip[end:]), zipLen: maxZip, mapping: i}
}

// split keeps the last off bytes of the zip of n, a child of m, in n and
// moves the bytes before them, with the data and children of n, to a new
// child of n.
func (m *suffixMapping[T]) split(n *node[T], off int) {
	if int(n.zipLen) <= off {
		return
	}
	end := n.zipLen - uint16(off)

	i, below := m.newMapping()
	// Room for the moved child and the one put usually adds next to it.
	below.grow(2)
	below.setChild(m.store.bytes[n.zip+uint64(end)-1], node[T]{
		zip:     n.zip,
		zipLen:  end - 1,
		mapping: n.mapping,
		has:     n.has,
		data:    n.data,
	})
	*n = node[T]{zip: n.zip + uint64(end), zipLen: uint16(off), mapping: i}
}

// get returns the val of the longest stored key that is a suffix of key, and
// its length n, so that key[len(key)-n:] is that stored key; ok reports whether any
// stored key matched, and if none did, val is the zero value and n is 0.
func (m *suffixMapping[T]) get(key []byte) (val T, n int, ok bool) {
	// Every mapping below m shares its store.
	s := m.store
	// match is the node where the longest stored key matched so far ends,
	// and left how much of key is left before it. Holding the node rather
	// than its data and length leaves the loop fewer values to keep.
	var match *node[T]
	left := 0
	rest := key
	for len(rest) != 0 {
		last := len(rest) - 1
		child := m.child(rest[last])
		if child == nil {
			break
		}
		rest = rest[:last]
		if child.zipLen != 0 {
			zip := s.bytes[child.zip : child.zip+uint64(child.zipLen)]
			if !bytes.HasSuffix(rest, zip) {
				break
			}
			rest = rest[:len(rest)-len(zip)]
		}
		if child.has {
			match, left = child, len(rest)
		}
		if child.mapping == 0 {
			break
		}
		m = s.mappings.at(child.mapping)
	}
	if match == nil {
		return val, 0, false
	}
	return match.data, len(key) - left, true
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
