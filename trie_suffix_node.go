package trie

import (
	"fmt"
	"io"
	"strings"
)

// suffixNode is a node of the suffix trie, the mirror image of node:
// zip holds the bytes before the byte that leads to the node.
type suffixNode[T any] struct {
	mapping *SuffixMapping[T]
	data    T
	has     bool
	zip     []byte
}

func (n *suffixNode[T]) String() string {
	var buf strings.Builder
	buf.WriteString("\n")
	n.deepString(&buf, nil, 1)
	return buf.String()
}

func (n *suffixNode[T]) deepString(w io.Writer, key []byte, deep int) {
	key = append(append([]byte(nil), n.zip...), key...)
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

// split keeps the last off bytes of zip in n and moves the bytes before them,
// with the data and mapping of n, to a new child, in a mapping from mappings.
func (n *suffixNode[T]) split(off int, mappings *arena[SuffixMapping[T]]) {
	if len(n.zip) <= off {
		return
	}
	end := len(n.zip) - off
	key := n.zip[:end]

	if off == 0 {
		n.zip = nil
	} else {
		n.zip = n.zip[end:]
	}

	car := key[end-1]
	cdr := key[: end-1 : end-1]
	if len(cdr) == 0 {
		cdr = nil
	}

	m := mappings.new()
	// Room for the moved child and the one put usually adds next to it.
	m.grow(2)
	m.setChild(car, suffixNode[T]{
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
