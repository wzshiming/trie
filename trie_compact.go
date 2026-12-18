package trie

// compact rebuilds s to hold what it does in the order of the keys, and in
// no more memory than that takes.
//
// A store is laid out as its trie was built: a mapping is numbered, and the
// bytes of a zip are placed, in the order they were put, and a block of
// nodes is wherever there was room when its children last outgrew one. So a
// walk of the trie, or a run of lookups in key order, goes back and forth
// over all of it. And there is room in it that nothing uses: blocks that
// children outgrew, the room each block has for more children, what the
// bytes and the chunks were given ahead of need, and whatever keys that were
// deleted left behind.
//
// The new store has the mappings, the blocks and the zips each in the order
// that a walk comes to them, so that it reads all three from end to end, and
// each of them is as large as what it holds: a block has room for the
// children it has, and the bytes and the chunks for what there is, but for
// the few elements left at the end of a chunk of nodes that the next block
// did not fit in.
//
// It moves every mapping and node, so a pointer to one, or the number of a
// mapping, is not valid after it. It returns the length of the longest key.
func compact[T any](s *store[node[T]]) (depth int) {
	if s.root.len == 0 {
		return 0
	}
	// How many nodes there are.
	nodes := uint32(s.root.len)
	for _, chunk := range s.mappings.chunks {
		for i := range chunk {
			nodes += uint32(chunk[i].len)
		}
	}

	to := store[node[T]]{bytes: make([]byte, 0, uint64(len(s.bytes))-s.dead)}
	to.mappings.want = s.mappings.used()
	// move moves the children src, which a key of so many bytes leads to.
	var move func(dst, src *children[node[T]], key int)
	move = func(dst, src *children[node[T]], key int) {
		n := uint32(src.len)
		// A chunk added for the block has room for the nodes yet to move.
		at := to.nodes.cut(n, nodes)
		nodes -= n
		*dst = children[node[T]]{bitmap: src.bitmap, nodes: at, len: src.len, cap: src.len}
		run := to.nodes.run(at, int(n))
		copy(run, s.nodes.run(src.nodes, int(n)))
		for i := range run {
			child := &run[i]
			child.zip = to.addBytes(s.bytes[child.zip : child.zip+uint64(child.zipLen)])
			// Every node leads to a key, so the longest way to a node is
			// the longest key.
			key := key + 1 + int(child.zipLen)
			if key > depth {
				depth = key
			}
			if child.mapping != 0 {
				from := s.mappings.at(child.mapping)
				var below *children[node[T]]
				child.mapping, below = to.mappings.add()
				move(below, from, key)
			}
		}
	}
	move(&to.root, &s.root, 0)
	*s = to
	return depth
}
