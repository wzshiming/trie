package trie

// tidy puts right the child for c of ch, in s, after it lost its value or a
// child of its own, so that the trie is as it would be had the key never
// been put:
//
//   - The mapping of the child is released if nothing is left in it.
//   - A child with neither a value nor children is removed: no key leads to
//     it. Its parent, which lost a child by that, is for the caller to tidy.
//   - A child with no value and a single child becomes one node with it,
//     which compresses the bytes of both and the byte between them, unless
//     those are more than a node compresses.
//
// before says where the bytes of a child are in a key: before those of its
// parent, as in a suffix trie, or after them.
func tidy[T any](s *store[node[T]], ch *children[node[T]], c byte, before bool) {
	n := ch.child(s, c)
	if n.mapping != 0 && s.mappings.at(n.mapping).len == 0 {
		s.release(n.mapping)
		n.mapping = 0
	}
	if n.has {
		return
	}
	if n.mapping == 0 {
		s.dead += uint64(n.zipLen)
		ch.removeChild(s, c)
		return
	}
	below := s.mappings.at(n.mapping)
	if below.len != 1 {
		return
	}
	only := s.nodes.elem(below.nodes, 0)
	size := int(n.zipLen) + 1 + int(only.zipLen)
	if size > maxZip {
		return
	}
	// The bytes of the two are wherever each was put, so those of the one
	// node are written anew, and theirs are dead.
	first, second := n, only
	if before {
		first, second = only, n
	}
	zip := uint64(len(s.bytes))
	s.bytes = append(s.bytes, s.bytes[first.zip:first.zip+uint64(first.zipLen)]...)
	s.bytes = append(s.bytes, below.first())
	s.bytes = append(s.bytes, s.bytes[second.zip:second.zip+uint64(second.zipLen)]...)
	s.dead += uint64(n.zipLen) + uint64(only.zipLen)
	i := n.mapping
	*n = node[T]{zip: zip, zipLen: uint16(size), mapping: only.mapping, has: only.has, data: only.data}
	s.release(i)
}

// sweep rewrites the bytes of s without the dead ones, once those are more
// than the bytes that are not and the nodes together. It walks the trie for
// that, which takes time in proportion to these, so each dead byte costs a
// constant amount of it, and the bytes take no more than a few times what
// the nodes compress however many keys are put and deleted. The zips are
// left in the order of the keys.
func sweep[T any](s *store[node[T]]) {
	live := uint64(len(s.bytes)) - s.dead
	if s.dead <= live+uint64(s.nodes.held-s.nodes.idle) {
		return
	}
	to := make([]byte, 0, live)
	var move func(ch *children[node[T]])
	move = func(ch *children[node[T]]) {
		run := s.nodes.run(ch.nodes, int(ch.len))
		for i := range run {
			n := &run[i]
			zip := uint64(len(to))
			to = append(to, s.bytes[n.zip:n.zip+uint64(n.zipLen)]...)
			n.zip = zip
			if n.mapping != 0 {
				move(s.mappings.at(n.mapping))
			}
		}
	}
	move(&s.root)
	s.bytes, s.dead = to, 0
}
