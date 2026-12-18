package trie

import (
	"math/rand"
	"testing"
)

func Test_children(t *testing.T) {
	order := rand.New(rand.NewSource(1)).Perm(256)
	var s store[node[int]]
	ch := &s.root
	for i, c := range order {
		ch.setChild(&s, byte(c), node[int]{data: c})
		if got := int(ch.len); got != i+1 {
			t.Fatalf("len = %d want %d", got, i+1)
		}
		// The block is the smallest that holds the children, or has one element more.
		if min := int(blockCaps[blockClass(i+1)]); int(ch.cap) != min && int(ch.cap) != min+1 {
			t.Fatalf("after %d inserts cap() = %d want %d or %d", i+1, int(ch.cap), min, min+1)
		}
		for _, d := range order[:i+1] {
			if got := ch.child(&s, byte(d)); got == nil || got.data != d {
				t.Fatalf("after %d inserts child(%d) = %v want data %d", i+1, d, got, d)
			}
		}
		for _, d := range order[i+1:] {
			if got := ch.child(&s, byte(d)); got != nil {
				t.Fatalf("after %d inserts child(%d) = %v want nil", i+1, d, got)
			}
		}
	}
	next := 0
	all := ch.each(&s, func(c byte, n *node[int]) bool {
		if int(c) != next || n.data != int(c) || n != ch.child(&s, c) {
			t.Errorf("each() = %d, %v want %d, data %d", c, n, next, next)
		}
		next++
		return true
	})
	if next != 256 || !all {
		t.Errorf("each() visited %d children and returned %v want 256, true", next, all)
	}
	if int(ch.cap) != 256 {
		t.Errorf("cap() = %d want 256", int(ch.cap))
	}
	visited := 0
	all = ch.each(&s, func(c byte, n *node[int]) bool {
		visited++
		return c != 100
	})
	if visited != 101 || all {
		t.Errorf("each() stopping at 100 visited %d children and returned %v want 101, false", visited, all)
	}
	ch.setChild(&s, 200, node[int]{data: -1})
	if got := ch.child(&s, 200); got == nil || got.data != -1 || ch.len != 256 {
		t.Errorf("replace: child(200) = %v, len = %d want data -1, 256", got, ch.len)
	}
	checkStore(t, &s)
}

func Test_childrenRemove(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	var s store[node[int]]
	ch := &s.root
	in := map[byte]bool{}
	for _, c := range r.Perm(256) {
		ch.setChild(&s, byte(c), node[int]{data: c + 1, has: true})
		in[byte(c)] = true
	}
	block := ch.nodes
	for i, c := range r.Perm(256) {
		// The first child is that for the least byte there is one for.
		least := 0
		for !in[byte(least)] {
			least++
		}
		if got := ch.first(); int(got) != least {
			t.Fatalf("after %d removals first() = %d want %d", i, got, least)
		}
		ch.removeChild(&s, byte(c))
		delete(in, byte(c))
		if int(ch.len) != 255-i || ch.cap != 256 || ch.nodes != block {
			t.Fatalf("after %d removals len = %d, cap = %d, block %#x want %d, 256, %#x", i+1, ch.len, ch.cap, ch.nodes, 255-i, block)
		}
		for d := 0; d < 256; d++ {
			got := ch.child(&s, byte(d))
			if !in[byte(d)] {
				if got != nil {
					t.Fatalf("after %d removals child(%d) = %v want nil", i+1, d, got)
				}
			} else if got == nil || got.data != d+1 {
				t.Fatalf("after %d removals child(%d) = %v want data %d", i+1, d, got, d+1)
			}
		}
		// What is beyond the children is zero, as in a new block.
		for k, n := range s.nodes.run(block, 256)[ch.len:] {
			if n != (node[int]{}) {
				t.Fatalf("after %d removals element %d of the block is %+v", i+1, int(ch.len)+k, n)
			}
		}
	}
	if ch.bitmap != [4]uint64{} {
		t.Errorf("with no children left the bitmap is %#x", ch.bitmap)
	}
	checkStore(t, &s)
	// The block takes children again.
	ch.setChild(&s, 7, node[int]{data: 8})
	if got := ch.child(&s, 7); got == nil || got.data != 8 || ch.len != 1 || ch.nodes != block || ch.first() != 7 {
		t.Errorf("after all removals: child(7) = %v, len = %d, first() = %d want data 8, 1, 7", got, ch.len, ch.first())
	}
}

func Test_childrenEmpty(t *testing.T) {
	// Children that never had a child have no block, and need nothing of the store.
	var s store[node[int]]
	ch := &s.root
	if int(ch.cap) != 0 || ch.child(&s, 0) != nil {
		t.Errorf("empty: cap() = %d, child(0) = %v want 0, nil", int(ch.cap), ch.child(&s, 0))
	}
	if !ch.each(&s, func(byte, *node[int]) bool { return false }) {
		t.Errorf("empty: each() = false want true")
	}
	if s.nodes.chunks != nil {
		t.Errorf("empty: the store has %d chunks of nodes", len(s.nodes.chunks))
	}
}

func Test_childrenGrow(t *testing.T) {
	var s store[node[int]]
	ch := &s.root
	ch.grow(&s, 2)
	if int(ch.cap) != 2 || ch.len != 0 {
		t.Fatalf("grow(2): cap() = %d, len = %d want 2, 0", int(ch.cap), ch.len)
	}
	first := ch.nodes
	ch.setChild(&s, 'b', node[int]{data: 2})
	ch.setChild(&s, 'a', node[int]{data: 1})
	if ch.nodes != first {
		t.Errorf("two children moved the block of two from %d to %d", first, ch.nodes)
	}
	ch.grow(&s, 5)
	if int(ch.cap) != 6 || ch.len != 2 {
		t.Errorf("grow(5): cap() = %d, len = %d want 6, 2", int(ch.cap), ch.len)
	}
	// The only block of the store has a chunk to itself: it grows where it is.
	if ch.nodes != first || s.nodes.idle != 0 || s.nodes.held != 6 {
		t.Errorf("grow(5): block at %#x, %d of %d elements idle want at %#x, 0 of 6", ch.nodes, s.nodes.idle, s.nodes.held, first)
	}
	for c, want := range map[byte]int{'a': 1, 'b': 2} {
		if got := ch.child(&s, c); got == nil || got.data != want {
			t.Errorf("grow(5): child(%q) = %v want data %d", c, got, want)
		}
	}
	checkStore(t, &s)
}

// Test_childrenShare grows many children in turn in one store: each takes up
// blocks the others outgrew, the nodes are packed when too many are idle,
// and no children disturb others.
func Test_childrenShare(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	var s store[node[int]]
	chs := []*children[node[int]]{&s.root}
	for len(chs) < 40 {
		_, ch := s.mappings.add()
		chs = append(chs, ch)
	}
	refs := make([]map[byte]int, len(chs))
	for k := range refs {
		refs[k] = map[byte]int{}
	}
	check := func() {
		t.Helper()
		for k, ch := range chs {
			seen := 0
			ch.each(&s, func(c byte, n *node[int]) bool {
				if want, ok := refs[k][c]; !ok || n.data != want {
					t.Errorf("children %d: each() = %d, %v want data %d, %v", k, c, n, want, ok)
				}
				seen++
				return true
			})
			if seen != len(refs[k]) {
				t.Errorf("children %d: each() visited %d children want %d", k, seen, len(refs[k]))
			}
		}
		checkStore(t, &s)
	}
	for i := 0; i < 6000; i++ {
		// Low numbers are picked more often, so the children differ in size.
		k := r.Intn(1 + r.Intn(len(chs)))
		c := byte(r.Intn(256))
		chs[k].setChild(&s, c, node[int]{data: i, has: true})
		refs[k][c] = i
		if i%1500 == 0 {
			check()
		}
	}
	check()
	// The store does not keep much more room than the nodes take.
	used, room := int(s.nodes.held-s.nodes.idle), 0
	for _, chunk := range s.nodes.chunks {
		room += cap(chunk)
	}
	t.Logf("%d elements in use, %d idle, room for %d in %d chunks", used, s.nodes.idle, room, len(s.nodes.chunks))
	if room > used+used/2 {
		t.Errorf("the arena has %d elements for the %d in use", room, used)
	}
}
