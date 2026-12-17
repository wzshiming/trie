package trie

import (
	"bytes"
	"fmt"
	"strings"
)

// tnode is a node as tests write it down: it holds its zip and its children
// itself, not by where they are in a store, so tries compare by shape alone.
type tnode[T any] struct {
	zip     []byte
	data    T
	has     bool
	mapping *tmapping[T]
}

// tmapping is a mapping as tests write it down, its children in ascending byte order.
type tmapping[T any] struct {
	children []tchild[T]
}

type tchild[T any] struct {
	c byte
	n *tnode[T]
}

func at[T any](c byte, n *tnode[T]) tchild[T] {
	return tchild[T]{c, n}
}

func mappingOf[T any](children ...tchild[T]) *tmapping[T] {
	return &tmapping[T]{children}
}

func (m *tmapping[T]) String() string {
	if m == nil {
		return "nil"
	}
	var buf strings.Builder
	buf.WriteString("{")
	for i, ch := range m.children {
		if i != 0 {
			buf.WriteString(", ")
		}
		fmt.Fprintf(&buf, "%d: zip %v", ch.c, ch.n.zip)
		if ch.n.has {
			fmt.Fprintf(&buf, " data %v", ch.n.data)
		}
		if ch.n.mapping != nil {
			fmt.Fprintf(&buf, " %v", ch.n.mapping)
		}
	}
	buf.WriteString("}")
	return buf.String()
}

// zipShape returns a copy of zip, or nil if it is empty, as tests write it down.
func zipShape(zip []byte) []byte {
	if len(zip) == 0 {
		return nil
	}
	return append([]byte(nil), zip...)
}

// rootMapping returns an empty mapping with a store of its own, as that of
// the root of a trie is.
func rootMapping[T any]() mapping[T] {
	s := &store[node[T]]{}
	return mapping[T]{&s.root, s}
}

// shapeOf returns m as tests write it down, or nil if m has nil children.
func shapeOf[T any](m mapping[T]) *tmapping[T] {
	if m.children == nil {
		return nil
	}
	out := &tmapping[T]{}
	m.each(m.store, func(c byte, n *node[T]) bool {
		out.children = append(out.children, at(c, &tnode[T]{
			zip:     zipShape(m.zip(n)),
			data:    n.data,
			has:     n.has,
			mapping: shapeOf(m.below(n)),
		}))
		return true
	})
	return out
}

// rootSuffixMapping is rootMapping for a suffixMapping.
func rootSuffixMapping[T any]() suffixMapping[T] {
	s := &store[node[T]]{}
	return suffixMapping[T]{&s.root, s}
}

// suffixShapeOf is shapeOf for a suffixMapping.
func suffixShapeOf[T any](m suffixMapping[T]) *tmapping[T] {
	if m.children == nil {
		return nil
	}
	out := &tmapping[T]{}
	m.each(m.store, func(c byte, n *node[T]) bool {
		out.children = append(out.children, at(c, &tnode[T]{
			zip:     zipShape(m.zip(n)),
			data:    n.data,
			has:     n.has,
			mapping: suffixShapeOf(m.below(n)),
		}))
		return true
	})
	return out
}

// mirrored reports whether s is the mirror image of m:
// the same nodes with the same data, each zip reversed.
func mirrored[T comparable](m, s *tmapping[T]) bool {
	if m == nil || s == nil {
		return m == nil && s == nil
	}
	if len(m.children) != len(s.children) {
		return false
	}
	for i, ch := range m.children {
		sc := s.children[i]
		if ch.c != sc.c || ch.n.has != sc.n.has || ch.n.data != sc.n.data ||
			!bytes.Equal(reversed(ch.n.zip), sc.n.zip) || !mirrored(ch.n.mapping, sc.n.mapping) {
			return false
		}
	}
	return true
}
