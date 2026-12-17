package trie

import (
	"fmt"
	"io"
	"math/bits"
	"strings"
)

// Mapping is a getter of the trie.
//
// Children are stored sparsely: bitmap marks which next bytes have a child,
// and children holds those children in ascending byte order.
type Mapping[T any] struct {
	bitmap   [4]uint64
	children []*node[T]
}

// index returns the position in children of the child for c, and whether it exists.
func (m *Mapping[T]) index(c byte) (int, bool) {
	word, bit := c>>6, uint64(1)<<(c&63)
	i := bits.OnesCount64(m.bitmap[word] & (bit - 1))
	for _, w := range m.bitmap[:word] {
		i += bits.OnesCount64(w)
	}
	return i, m.bitmap[word]&bit != 0
}

// child returns the child for c, or nil.
func (m *Mapping[T]) child(c byte) *node[T] {
	if m.bitmap[c>>6]&(uint64(1)<<(c&63)) == 0 {
		return nil
	}
	i, _ := m.index(c)
	return m.children[i]
}

// setChild sets the child for c, inserting it in byte order if absent.
func (m *Mapping[T]) setChild(c byte, n *node[T]) {
	i, ok := m.index(c)
	if ok {
		m.children[i] = n
		return
	}
	m.bitmap[c>>6] |= uint64(1) << (c & 63)
	m.children = append(m.children, nil)
	copy(m.children[i+1:], m.children[i:])
	m.children[i] = n
}

// each calls f for every child in ascending byte order.
func (m *Mapping[T]) each(f func(c byte, n *node[T])) {
	i := 0
	for word, w := range m.bitmap {
		for ; w != 0; w &= w - 1 {
			f(byte(word<<6|bits.TrailingZeros64(w)), m.children[i])
			i++
		}
	}
}

func (m *Mapping[T]) String() string {
	var buf strings.Builder
	buf.WriteString("\n")
	m.deepString(&buf, nil, 1)
	return buf.String()
}

func (m *Mapping[T]) deepString(w io.Writer, key []byte, deep int) {
	m.each(func(c byte, v *node[T]) {
		deepin(w, deep)
		fmt.Fprintf(w, "[%d] %q:\n", c, []byte{c})
		v.deepString(w, append(key, c), deep+1)
	})
	if len(m.children) == 0 {
		deepin(w, deep)
		fmt.Fprintf(w, "nil\n")
	}
}

func (m *Mapping[T]) walk(buf []byte, f func(k []byte, v T)) {
	m.each(func(c byte, v *node[T]) {
		tmp := buf
		tmp = append(tmp, c)
		if len(v.zip) != 0 {
			tmp = append(tmp, v.zip...)
		}

		if v.has {
			f(tmp, v.data)
		}

		if v.mapping != nil {
			v.mapping.walk(tmp, f)
		}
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
		m.setChild(car, &node[T]{
			zip:  append([]byte(nil), cdr...),
			data: val,
			has:  true,
		})
		return true
	}

	if len(child.zip) != 0 {
		diff := bytesDiff(child.zip, cdr)
		if diff == -1 {
			cdr = nil
		} else {
			child.split(diff)
			cdr = cdr[diff:]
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
	return child.mapping.put(cdr, val)
}

// Get returns the val of the longest stored key that is a prefix of key.
func (m *Mapping[T]) Get(key []byte) (val T, current *Mapping[T], finish bool) {
	return m.get(nil, key, val, finish)
}

func (m *Mapping[T]) get(prev *Mapping[T], key []byte, defaulted T, has bool) (val T, current *Mapping[T], finish bool) {
	if len(key) == 0 {
		return defaulted, prev, has
	}
	car := key[0]
	cdr := key[1:]

	child := m.child(car)
	if child == nil {
		return defaulted, prev, has
	}

	if len(child.zip) != 0 {
		var diff int
		if len(cdr) != 0 {
			diff = bytesDiff(child.zip, cdr)
			if diff == -1 {
				if child.has {
					return child.data, m, true
				}
				return defaulted, prev, has
			}
		}

		if len(child.zip) > diff {
			return defaulted, prev, has
		}

		cdr = cdr[diff:]
	}

	if len(cdr) == 0 {
		if child.has {
			return child.data, m, true
		}
		return defaulted, prev, has
	}

	if child.mapping == nil {
		if child.has {
			return child.data, child.mapping, true
		}
		return defaulted, prev, has
	}

	if child.has {
		return child.mapping.get(m, cdr, child.data, true)
	}
	return child.mapping.get(prev, cdr, defaulted, has)
}

func bytesDiff(a, b []byte) int {
	min := len(a)
	max := len(b)
	if min > max {
		min, max = max, min
	}
	for i := 0; i != min; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	if min == max {
		return -1
	}
	return min
}

func deepin(w io.Writer, deep int) {
	for i := 0; i != deep; i++ {
		fmt.Fprint(w, "-")
	}
}
