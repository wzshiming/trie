package trie

import (
	"fmt"
	"io"
	"strings"
)

type node[T any] struct {
	mapping *Mapping[T]
	data    T
	has     bool
	zip     []byte
}

func (n *node[T]) String() string {
	var buf strings.Builder
	buf.WriteString("\n")
	n.deepString(&buf, nil, 1)
	return buf.String()
}

func (n *node[T]) deepString(w io.Writer, key []byte, deep int) {
	key = append(key, n.zip...)
	deepin(w, deep)
	fmt.Fprintf(w, "key:  %v %q\n", key, key)
	deepin(w, deep)
	fmt.Fprintf(w, "zip:  %v %q\n", n.zip, n.zip)
	deepin(w, deep)
	if n.has {
		fmt.Fprintf(w, "data: %v\n", n.data)
	} else {
		fmt.Fprintf(w, "data: <empty>\n")
	}
	deepin(w, deep)
	if n.mapping != nil {
		fmt.Fprintf(w, "mapping:\n")
		n.mapping.deepString(w, key, deep+1)
	} else {
		fmt.Fprintf(w, "mapping: <empty>\n")
	}
}

// split keeps the first off bytes of zip in n and moves the bytes after them,
// with the data and mapping of n, to a new child, in a mapping from mappings.
func (n *node[T]) split(off int, mappings *arena[Mapping[T]]) {
	if len(n.zip) <= off {
		return
	}
	key := n.zip[off:]

	if off == 0 {
		n.zip = nil
	} else {
		n.zip = n.zip[:off:off]
	}

	car := key[0]
	cdr := key[1:]
	if len(cdr) == 0 {
		cdr = nil
	}

	m := mappings.new()
	// Room for the moved child and the one put usually adds next to it.
	m.grow(2)
	m.setChild(car, node[T]{
		mapping: n.mapping,
		zip:     cdr,
		data:    n.data,
		has:     n.has,
	})
	n.mapping = m

	// empty data
	var t T
	n.data = t
	n.has = false
}
