package trie

// maxZip is the most bytes a node compresses: a longer run continues in a
// chain of nodes, each of which has no data and a single child.
const maxZip = 1<<16 - 1

// node is a child in a mapping of a trie or a suffix trie. It holds no pointer
// of its own, only the data's if T has one: it refers to its zip and to its
// children by where they are in the store of its mapping. So the garbage
// collector need not scan the arrays of nodes, most of a trie, when T holds
// no pointer; and a node takes 15 bytes besides its data, before padding:
// 24 in all with an int.
type node[T any] struct {
	// zip is the offset in the store's bytes of the bytes the node compresses:
	// those after the byte that leads to it in a trie, those before it in a
	// suffix trie. zipLen is how many there are.
	zip uint64
	// mapping is the number of the mapping in the store that holds the
	// children of the node, or 0 if it has none.
	mapping uint32
	zipLen  uint16
	has     bool
	data    T
}
