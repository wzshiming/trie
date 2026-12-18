package trie

import (
	"bytes"
	"math"
	"testing"
)

func Test_slab(t *testing.T) {
	var s slab[int]
	var got []*int
	var nums []uint32
	seen := map[uint32]bool{0: true}
	for i := 1; i <= 5<<slabShift; i++ {
		n, p := s.add()
		if seen[n] || *p != 0 {
			t.Fatalf("add() = %d, %d want a number not given yet, and 0", n, *p)
		}
		seen[n] = true
		*p = i
		got, nums = append(got, p), append(nums, n)
	}
	// Elements added later must leave the earlier ones where they are.
	for i, p := range got {
		if q := s.at(nums[i]); q != p || *q != i+1 {
			t.Fatalf("at(%d) = %p holding %d want %p holding %d", nums[i], q, *q, p, i+1)
		}
	}
	// The chunks hold them in order, the first none.
	i := 0
	for c, chunk := range s.chunks {
		want := 1 << slabShift
		if c == 0 {
			want = 0
		} else if c <= slabShift {
			want = 1 << (c - 1)
		}
		if c == len(s.chunks)-1 {
			if cap(chunk) != want {
				t.Errorf("the last chunk has cap %d want %d", cap(chunk), want)
			}
		} else if len(chunk) != want || cap(chunk) != want {
			t.Errorf("chunk %d has len %d, cap %d want %d", c, len(chunk), cap(chunk), want)
		}
		for off := range chunk {
			if nums[i] != uint32(c)<<slabShift|uint32(off) || &chunk[off] != got[i] {
				t.Fatalf("element %d is numbered %#x want chunk %d, place %d", i, nums[i], c, off)
			}
			i++
		}
	}
	if i != len(got) || int(s.len) != len(got) {
		t.Errorf("the chunks hold %d elements, len = %d want %d", i, s.len, len(got))
	}
}

// Test_slabRelease checks that an element that is released is zero, keeps
// its number, and is the next that add returns, before any new one.
func Test_slabRelease(t *testing.T) {
	var s slab[int]
	var nums []uint32
	for i := 1; i <= 100; i++ {
		n, p := s.add()
		*p = i
		nums = append(nums, n)
	}
	released := []uint32{nums[3], nums[99], nums[0], nums[50]}
	for i, n := range released {
		s.release(n)
		if *s.at(n) != 0 || int(s.used()) != 99-i || s.len != 100 {
			t.Fatalf("release(%d) left %d there, used() = %d, len = %d want 0, %d, 100", n, *s.at(n), s.used(), s.len, 99-i)
		}
	}
	// The others are as they were.
	for i, n := range nums {
		want := i + 1
		for _, r := range released {
			if r == n {
				want = 0
			}
		}
		if got := *s.at(n); got != want {
			t.Errorf("at(%d) = %d want %d", n, got, want)
		}
	}
	// Those released are given out again, the last first, and then new ones.
	for i := len(released) - 1; i >= 0; i-- {
		n, p := s.add()
		if n != released[i] || p != s.at(n) || *p != 0 {
			t.Fatalf("add() = %d holding %d want %d holding 0", n, *p, released[i])
		}
		*p = -1
	}
	if s.used() != 100 || s.len != 100 {
		t.Errorf("used() = %d, len = %d want 100, 100", s.used(), s.len)
	}
	n, p := s.add()
	for _, old := range nums {
		if n == old {
			t.Errorf("add() = %d, which is in use", n)
		}
	}
	if *p != 0 || s.used() != 101 || s.len != 101 {
		t.Errorf("add() holds %d, used() = %d, len = %d want 0, 101, 101", *p, s.used(), s.len)
	}
}

// Test_storeRelease checks that releasing a mapping gives up the block of
// its nodes with it.
func Test_storeRelease(t *testing.T) {
	var s store[node[*int]]
	s.root.setChild(&s, 'r', node[*int]{has: true})
	i, ch := s.mappings.add()
	for c := 0; c < 10; c++ {
		ch.setChild(&s, byte(c), node[*int]{data: new(int), has: true})
	}
	// And one that never had a child has no block.
	j, _ := s.mappings.add()
	block, room := ch.nodes, int(ch.cap)
	idle := s.nodes.idle
	s.release(i)
	s.release(j)
	if s.nodes.idle != idle+uint32(room) || s.mappings.used() != 0 {
		t.Errorf("release() left %d nodes idle, %d mappings in use want %d, 0", s.nodes.idle, s.mappings.used(), idle+uint32(room))
	}
	for k, n := range s.nodes.run(block, room) {
		if n != (node[*int]{}) {
			t.Errorf("release() left node %d of the block as %+v", k, n)
		}
	}
	checkStore(t, &s)
	// The next mapping has a number that was released, and a block of the
	// nodes that were.
	k, ch := s.mappings.add()
	ch.grow(&s, room)
	if k != i && k != j || s.mappings.len != 2 || ch.nodes != block || s.nodes.idle != idle {
		t.Errorf("the next mapping is %#x with its nodes at %#x, of %d mappings, and %d nodes are idle want %#x, %#x, 2, %d",
			k, ch.nodes, s.mappings.len, s.nodes.idle, j, block, idle)
	}
	checkStore(t, &s)
}

// Test_slabWant checks that a slab made for a number of elements has room
// for just those once it holds them, and goes on as any other after.
func Test_slabWant(t *testing.T) {
	for _, want := range []uint32{1, 2, 3, 5, 100, slabMask, slabMask + 1, slabMask + 2, 1500, 3 << slabShift, 3<<slabShift + 7} {
		s := slab[uint32]{want: want}
		var got []*uint32
		var nums []uint32
		seen := map[uint32]bool{0: true}
		add := func() {
			n, p := s.add()
			if seen[n] || *p != 0 {
				t.Fatalf("want %d: add() = %d, %d want a number not given yet, and 0", want, n, *p)
			}
			seen[n] = true
			*p = n
			got, nums = append(got, p), append(nums, n)
		}
		for s.len < want {
			add()
		}
		room := 0
		for _, chunk := range s.chunks {
			room += cap(chunk)
		}
		if room != int(want) {
			t.Errorf("want %d: the chunks have room for %d", want, room)
		}
		// The chunks added after are of the size that any slab has there.
		short := len(s.chunks)
		for i := 0; i < 3<<slabShift; i++ {
			add()
		}
		for c := short; c < len(s.chunks); c++ {
			size := 1 << slabShift
			if c <= slabShift {
				size = 1 << (c - 1)
			}
			if cap(s.chunks[c]) != size {
				t.Errorf("want %d: chunk %d, added after, has cap %d want %d", want, c, cap(s.chunks[c]), size)
			}
		}
		for i, p := range got {
			if q := s.at(nums[i]); q != p || *q != nums[i] {
				t.Fatalf("want %d: at(%d) = %p holding %d want %p holding %d", want, nums[i], q, *q, p, nums[i])
			}
		}
		if int(s.len) != len(got) {
			t.Errorf("want %d: len = %d want %d", want, s.len, len(got))
		}
	}
}

func Test_slabFull(t *testing.T) {
	// The last element that a number can name is the last of the last
	// chunk. slabMax leaves the numbers of a chunk to spare, but for one:
	// those that a chunk made short for want has no element for.
	chunks, left := 0, uint64(slabMax)+slabMask
	for size := uint64(1); left >= size; chunks++ {
		left -= size
		if size < 1<<slabShift {
			size *= 2
		}
	}
	if last := uint64(chunks)<<slabShift | slabMask; left != 0 || last != math.MaxUint32 {
		t.Errorf("slabMax elements and %d more fill %d chunks, the last numbered %#x, with %d left over want %#x and none",
			slabMask, chunks, last, left, uint32(math.MaxUint32))
	}
	s := slab[int]{len: slabMax}
	defer func() {
		if recover() == nil {
			t.Errorf("add() to a full slab did not panic")
		}
	}()
	s.add()
}

func Test_storeAddBytes(t *testing.T) {
	var s store[node[int]]
	offs := []uint64{s.addBytes([]byte("abc")), s.addBytes(nil), s.addBytes([]byte("de"))}
	if offs[0] != 0 || offs[1] != 3 || offs[2] != 3 || !bytes.Equal(s.bytes, []byte("abcde")) {
		t.Errorf("addBytes() = %v, bytes %q want [0 3 3], %q", offs, s.bytes, "abcde")
	}
}

func Test_storePack(t *testing.T) {
	var s store[node[int]]
	chs := []*children[node[int]]{&s.root}
	for len(chs) < 25 {
		_, ch := s.mappings.add()
		chs = append(chs, ch)
	}
	// They grow in turn, so that they outgrow blocks that lie between
	// those of others; children k have k children, and the first none:
	// they have no block to move.
	want := make([]map[byte]int, len(chs))
	for k := range chs {
		want[k] = map[byte]int{}
	}
	for c := 0; c < len(chs); c++ {
		for k := c + 1; k < len(chs); k++ {
			chs[k].setChild(&s, byte(c*7), node[int]{data: 1000*k + c})
			want[k][byte(c*7)] = 1000*k + c
		}
	}
	check := func(what string) {
		t.Helper()
		for k, ch := range chs {
			got := map[byte]int{}
			ch.each(&s, func(c byte, n *node[int]) bool {
				got[c] = n.data
				return true
			})
			if len(got) != len(want[k]) {
				t.Errorf("%s: children %d = %v want %v", what, k, got, want[k])
			}
			for c, v := range want[k] {
				if got[c] != v {
					t.Errorf("%s: children %d = %v want %v", what, k, got, want[k])
					break
				}
			}
		}
		checkStore(t, &s)
	}
	check("grown")
	used := 0
	for _, ch := range chs {
		used += int(ch.cap)
	}
	if s.nodes.idle == 0 || int(s.nodes.held-s.nodes.idle) != used {
		t.Fatalf("grown: %d of %d elements idle want some, and %d in use", s.nodes.idle, s.nodes.held, used)
	}

	// Packed, the blocks lie one after another in the order of their
	// children, in a chunk that they fill.
	old := &s.nodes.chunks[1][0]
	s.pack()
	check("packed")
	at := uint32(1 << chunkBits)
	for k, ch := range chs[1:] {
		if ch.nodes != at {
			t.Errorf("packed: block of children %d at %#x want %#x", k+1, ch.nodes, at)
		}
		at += uint32(ch.cap)
	}
	if chs[0].nodes != 0 {
		t.Errorf("packed: children with no child have block %#x", chs[0].nodes)
	}
	if a := &s.nodes; &a.chunks[1][0] == old || len(a.chunks) != 2 || cap(a.chunks[1]) != used || int(a.held) != used || a.idle != 0 {
		t.Errorf("packed: %d elements in %d chunks, the last of %d, %d idle want %d in a new chunk of as many, 0 idle",
			a.held, len(a.chunks), cap(a.chunks[len(a.chunks)-1]), a.idle, used)
	}

	// With few idle, packFor moves nothing, though the arena has no room.
	old = &s.nodes.chunks[1][0]
	if s.packFor(blockClass(2)); s.nodes.fits(blockClass(2)) || &s.nodes.chunks[1][0] != old {
		t.Errorf("packFor() with nothing idle moved the nodes")
	}
	// Nor with many, if one of them will do.
	tighten(&s)
	check("tightened")
	old = &s.nodes.chunks[1][0]
	if s.packFor(blockClass(1)); !s.nodes.fits(blockClass(1)) || &s.nodes.chunks[1][0] != old {
		t.Errorf("packFor() with a free block moved the nodes")
	}
	// With many idle and none of them large enough, it packs.
	if s.nodes.fits(blockClass(2)) {
		t.Fatalf("tightened: a block of 2 fits")
	}
	if s.packFor(blockClass(2)); &s.nodes.chunks[1][0] == old || s.nodes.idle != 0 {
		t.Errorf("packFor() with no room and %d of %d elements idle did not pack the nodes", s.nodes.idle, s.nodes.held)
	}
	check("packed for a block")
}

// Test_storePackChunks grows and packs more nodes than a chunk holds.
func Test_storePackChunks(t *testing.T) {
	var s store[node[int]]
	var chs []*children[node[int]]
	for len(chs) < 300 {
		_, ch := s.mappings.add()
		chs = append(chs, ch)
	}
	for c := 0; c < 256; c++ {
		for k, ch := range chs {
			ch.setChild(&s, byte(c), node[int]{data: k<<8 | c})
		}
	}
	check := func(what string) {
		t.Helper()
		for k, ch := range chs {
			n := 0
			ch.each(&s, func(c byte, nd *node[int]) bool {
				if nd.data != k<<8|int(c) {
					t.Errorf("%s: children %d: child %d holds %#x", what, k, c, nd.data)
				}
				n++
				return true
			})
			if n != 256 {
				t.Errorf("%s: children %d have %d children want 256", what, k, n)
			}
		}
		checkStore(t, &s)
	}
	check("grown")
	if len(s.nodes.chunks) < 3 {
		t.Fatalf("grown: %d elements in %d chunks want more than one that holds any", s.nodes.held, len(s.nodes.chunks))
	}
	s.pack()
	check("packed")
	if a := &s.nodes; len(a.chunks) < 3 || cap(a.chunks[1]) != 1<<chunkBits || a.held-a.idle != 300*256 {
		t.Errorf("packed: %d elements, %d idle, in %d chunks, the first of %d want %d in use, in more than one chunk, the first of %d",
			a.held, a.idle, len(a.chunks)-1, cap(a.chunks[1]), 300*256, 1<<chunkBits)
	}
}

func Test_storePackEmpty(t *testing.T) {
	var s store[node[int]]
	s.packFor(blockClass(1))
	s.pack()
	if s.nodes.chunks != nil {
		t.Fatalf("pack() of an empty store made %d chunks", len(s.nodes.chunks))
	}
	checkStore(t, &s)
	// The first chunk holds nothing, so that no block is 0.
	if at, _ := s.nodes.alloc(blockClass(1)); at != 1<<chunkBits || s.nodes.held != 1 {
		t.Errorf("alloc() in a new arena = %#x, of %d elements want %#x, of 1", at, s.nodes.held, 1<<chunkBits)
	}
}
