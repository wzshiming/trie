package trie

import (
	"math/bits"
	"math/rand"
	"reflect"
	"testing"
)

// checkArena checks that the blocks of chs, the free blocks of a and its
// spare run share no element, that the free ones are zero and as many as a
// counts idle, and that together they hold every element of a but those no
// block was cut from yet, which are zero: none was lost. It also checks that
// each of chs counts its children right.
func checkArena[N any](t *testing.T, a *arena[N], chs []*children[N]) {
	t.Helper()
	// owner is, for each element of each chunk, what holds it: 0 nothing,
	// 1 a block in use, 2 a free one.
	owner := make([][]uint8, len(a.chunks))
	held := 0
	for c, chunk := range a.chunks {
		owner[c] = make([]uint8, len(chunk))
		held += len(chunk)
		if cap(chunk) > 1<<chunkBits || c != len(a.chunks)-1 && len(chunk) != cap(chunk) {
			t.Errorf("chunk %d of %d has %d of %d elements in blocks", c, len(a.chunks), len(chunk), cap(chunk))
		}
	}
	if len(a.chunks) > 1<<chunkBits || len(a.chunks) != 0 && cap(a.chunks[0]) != 0 {
		t.Errorf("%d chunks, the first not empty", len(a.chunks))
	}
	if int(a.held) != held {
		t.Errorf("held = %d with %d elements cut", a.held, held)
	}
	idle := uint32(0)
	zero := func(what string, at uint32, run []N) {
		for i, e := range run {
			if !reflect.ValueOf(e).IsZero() {
				t.Errorf("%s: the %d elements at %#x hold %v at %d", what, len(run), at, e, i)
				return
			}
		}
	}
	claim := func(what string, at, size uint32, as uint8) {
		c, off := int(at>>chunkBits), int(at&chunkMask)
		if at == 0 || c >= len(owner) || off+int(size) > len(owner[c]) {
			t.Errorf("%s: block %#x of %d elements is not in a chunk of the arena", what, at, size)
			return
		}
		for i := off; i < off+int(size); i++ {
			if owner[c][i] != 0 {
				t.Errorf("%s: block %#x of %d elements shares its element %d", what, at, size, i-off)
				return
			}
			owner[c][i] = as
		}
		if as == 2 {
			idle += size
			zero(what, at, a.run(at, int(size)))
		}
	}
	for k, ch := range chs {
		n := 0
		for _, w := range ch.bitmap {
			n += bits.OnesCount64(w)
		}
		if int(ch.len) != n || n > int(ch.cap) {
			t.Errorf("children %d: len = %d, cap() = %d with %d bits set", k, ch.len, ch.cap, n)
		}
		if ch.nodes != 0 {
			claim("in use", ch.nodes, uint32(ch.cap), 1)
		}
	}
	for class, free := range a.free {
		for _, at := range free {
			claim("free", at, uint32(blockCaps[class]), 2)
		}
	}
	if a.spareLen != 0 {
		claim("spare", a.spare, a.spareLen, 2)
	}
	if idle != a.idle {
		t.Errorf("idle = %d with %d elements free", a.idle, idle)
	}
	for c := range owner {
		for i, o := range owner[c] {
			if o == 0 {
				t.Errorf("element %d of chunk %d is in %d blocks", i, c, o)
				break
			}
		}
	}
	if last := len(a.chunks) - 1; last >= 0 {
		chunk := a.chunks[last]
		zero("no block yet", uint32(last)<<chunkBits|uint32(len(chunk)), chunk[len(chunk):cap(chunk)])
	}
}

// checkStore is checkArena for the nodes of s and all the children it holds.
func checkStore[N any](t *testing.T, s *store[N]) {
	t.Helper()
	chs := []*children[N]{&s.root}
	for _, chunk := range s.mappings.chunks {
		for i := range chunk {
			chs = append(chs, &chunk[i])
		}
	}
	checkArena(t, &s.nodes, chs)
}

// tighten leaves the arena of s with no room for a block of more than one
// element, and so many single ones free that it has to pack the nodes for
// the next such block.
func tighten[N any](s *store[N]) {
	s.pack()
	a := &s.nodes
	last := len(a.chunks) - 1
	if last < 0 {
		// It holds no nodes to pack.
		return
	}
	a.chunks[last] = a.chunks[last][:len(a.chunks[last]):len(a.chunks[last])]
	n := a.held/packIdle + 1
	a.chunks = append(a.chunks, make([]N, n))
	a.held += n
	for i := uint32(0); i < n; i++ {
		a.carve(uint32(last+1)<<chunkBits|i, 1)
	}
	a.idle += n
}

func Test_blockCaps(t *testing.T) {
	if blockCaps[0] != 1 || blockCaps[len(blockCaps)-1] != 256 {
		t.Errorf("blockCaps go from %d to %d want from 1 to 256", blockCaps[0], blockCaps[len(blockCaps)-1])
	}
	for c := 1; c < len(blockCaps); c++ {
		prev := int(blockCaps[c-1])
		want := prev + prev/4 + 1
		if want > 256 {
			want = 256
		}
		if int(blockCaps[c]) != want {
			t.Errorf("blockCaps[%d] = %d want %d, a quarter more than %d and one more", c, blockCaps[c], want, prev)
		}
	}
	for n := 0; n <= 256; n++ {
		c := blockClass(n)
		if int(blockCaps[c]) < n || c != 0 && int(blockCaps[c-1]) >= n {
			t.Errorf("blockClass(%d) = %d, of %d elements", n, c, blockCaps[c])
		}
	}
}

func Test_arena(t *testing.T) {
	var a arena[int]
	a.extend(23, 0)
	c1, c2, c3, c4, c6, c8 := blockClass(1), blockClass(2), blockClass(3), blockClass(4), blockClass(6), blockClass(8)
	// at is the index of the element at off in the chunk added.
	at := func(off uint32) uint32 { return 1<<chunkBits | off }
	alloc := func(what string, class uint8, want uint32, wantClass uint8) {
		t.Helper()
		if !a.fits(class) {
			t.Fatalf("%s: fits() of %d elements = false", what, blockCaps[class])
		}
		got, gotClass := a.alloc(class)
		if got != at(want) || gotClass != wantClass || len(a.chunks) != 2 {
			t.Fatalf("%s: alloc() of %d elements = %#x, of %d, in %d chunks want %#x, of %d, in 2",
				what, blockCaps[class], got, blockCaps[gotClass], len(a.chunks), at(want), blockCaps[wantClass])
		}
	}
	state := func(what string, idle, spare, spareLen uint32, free map[uint8][]uint32) {
		t.Helper()
		for class := range blockCaps {
			var got, want []uint32
			if class < len(a.free) {
				got = append(got, a.free[class]...)
			}
			for _, off := range free[uint8(class)] {
				want = append(want, at(off))
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s: free blocks of %d elements = %#x want %#x", what, blockCaps[class], got, want)
			}
		}
		if a.idle != idle || a.spareLen != spareLen || spareLen != 0 && a.spare != at(spare) {
			t.Errorf("%s: idle = %d, spare = %#x, %d want %d and %#x, %d", what, a.idle, a.spare, a.spareLen, idle, at(spare), spareLen)
		}
	}
	// Blocks are cut one after another, from the start of the chunk.
	alloc("first", c1, 0, c1)
	alloc("second", c4, 1, c4)
	alloc("third", c6, 5, c6)
	alloc("fourth", c2, 11, c2)
	alloc("fifth", c8, 13, c8)
	state("all in use", 0, 0, 0, nil)

	// A block released is spare, and the next one allocated that it holds.
	a.release(at(1), 4)
	state("released", 4, 1, 4, nil)
	alloc("released", c4, 1, c4)

	// Blocks released next to each other make one spare run, whichever
	// side they are on. One released elsewhere takes its place, and the
	// run becomes free blocks: of 10, 8 and 2.
	a.release(at(1), 4)
	a.release(at(5), 6)
	state("released after the spare run", 10, 1, 10, nil)
	a.release(at(13), 8)
	state("released apart", 18, 13, 8, map[uint8][]uint32{c8: {1}, c2: {9}})
	a.release(at(11), 2)
	state("released before the spare run", 20, 11, 10, map[uint8][]uint32{c8: {1}, c2: {9}})

	// A block comes from a free one of its size, or else from the spare run.
	alloc("from the spare run", c3, 11, c3)
	alloc("from a free block", c2, 9, c2)
	alloc("from the spare run", c6, 14, c6)
	// With neither, it is cut from a larger free block, the rest of which stays free.
	alloc("from a larger block", c4, 1, c4)
	state("cut from a larger block", 5, 20, 1, map[uint8][]uint32{c4: {5}})
	// But a rest of one element stays with the block.
	alloc("the block one larger", c3, 5, c4)
	alloc("the last of the spare run", c1, 20, c1)
	state("all in use", 0, 0, 0, map[uint8][]uint32{})
	// With nothing free, it is cut from the elements no block has held.
	alloc("new", c2, 21, c2)

	// And with those used up, there is no room in the chunk.
	if len(a.chunks[1]) != cap(a.chunks[1]) || a.fits(c1) {
		t.Errorf("full: fits() = %v with %d of %d elements in blocks", a.fits(c1), len(a.chunks[1]), cap(a.chunks[1]))
	}
	a.release(at(21), 2)
	if !a.fits(c1) || !a.fits(c2) || a.fits(c3) {
		t.Errorf("two spare: fits() of 1, 2, 3 = %v, %v, %v want true, true, false", a.fits(c1), a.fits(c2), a.fits(c3))
	}
	a.release(at(0), 1)
	a.release(at(14), 6)
	// The spare run has 6 and the free blocks 2 and 1: a block of 3 or 4 is cut from the run.
	if !a.fits(c3) || !a.fits(c6) || a.fits(c8) {
		t.Errorf("six spare: fits() of 3, 6, 8 = %v, %v, %v want true, true, false", a.fits(c3), a.fits(c6), a.fits(c8))
	}
	// A block that does not fit is cut from a new chunk, as large as the
	// block or as a quarter of what the arena holds.
	for _, want := range []struct {
		chunk uint32
		size  int
	}{{2, 8}, {3, 8}, {4, (23 + 8 + 8) / 4}} {
		got, _ := a.alloc(c8)
		if got != want.chunk<<chunkBits || len(a.chunks) != int(want.chunk)+1 || cap(a.chunks[want.chunk]) != want.size {
			t.Errorf("alloc() with no room = %#x, in %d chunks, the last of %d want %#x, in %d, the last of %d",
				got, len(a.chunks), cap(a.chunks[len(a.chunks)-1]), want.chunk<<chunkBits, want.chunk+1, want.size)
		}
	}
}

// Test_arenaAlone checks that a block which is most of an arena has a chunk
// to itself, and outgrows it in place.
func Test_arenaAlone(t *testing.T) {
	var a arena[int]
	c2, c4, c6 := blockClass(2), blockClass(4), blockClass(6)
	first, _ := a.alloc(c2)
	if first != 1<<chunkBits || !a.alone(first, 2) || a.held != 2 {
		t.Fatalf("alloc() in a new arena = %#x, alone() = %v, held = %d want %#x, true, 2", first, a.alone(first, 2), a.held, 1<<chunkBits)
	}
	copy(a.run(first, 2), []int{7, 8})
	a.swell(first, c4)
	if got := a.run(first, 4); !reflect.DeepEqual(got, []int{7, 8, 0, 0}) || !a.alone(first, 4) || a.held != 4 || a.idle != 0 {
		t.Fatalf("swell() left %v, alone() = %v, held = %d, idle = %d want [7 8 0 0], true, 4, 0", got, a.alone(first, 4), a.held, a.idle)
	}
	// So has the next, as large as it. Two in one chunk are not alone.
	second, _ := a.alloc(c4)
	if second != 2<<chunkBits || !a.alone(second, 4) {
		t.Errorf("alloc() of as many again = %#x, alone() = %v want %#x, true", second, a.alone(second, 4), 2<<chunkBits)
	}
	a.extend(12, 0)
	third, _ := a.alloc(c6)
	fourth, _ := a.alloc(c6)
	if third != 3<<chunkBits || fourth != 3<<chunkBits|6 || a.alone(third, 6) || a.alone(fourth, 6) {
		t.Errorf("alloc() twice in a chunk of 12 = %#x, %#x, alone() = %v, %v want %#x, %#x, false, false",
			third, fourth, a.alone(third, 6), a.alone(fourth, 6), 3<<chunkBits, 3<<chunkBits|6)
	}
	checkArena(t, &a, []*children[int]{{nodes: first, cap: 4}, {nodes: second, cap: 4}, {nodes: third, cap: 6}, {nodes: fourth, cap: 6}})
}

// Test_arenaChunks checks what happens where a chunk ends.
func Test_arenaChunks(t *testing.T) {
	c1, c3, c4, c256 := blockClass(1), blockClass(3), blockClass(4), blockClass(256)
	t.Run("rest", func(t *testing.T) {
		// A chunk of 8 with 5 cut: the 3 left are too few for a block of
		// 4, which takes a new chunk, and become a free block.
		var a arena[int]
		a.extend(8, 0)
		a.alloc(c4)
		a.alloc(c1)
		if got, _ := a.alloc(c4); got != 2<<chunkBits {
			t.Fatalf("alloc() of 4 with 3 left = %#x want %#x", got, 2<<chunkBits)
		}
		if a.idle != 3 || a.held != 12 || len(a.chunks[1]) != 8 {
			t.Fatalf("idle = %d, held = %d, the first chunk %d long want 3, 12 and 8", a.idle, a.held, len(a.chunks[1]))
		}
		if got, class := a.alloc(c3); got != 1<<chunkBits|5 || class != c3 {
			t.Errorf("alloc() of 3 = %#x, of %d want %#x, of 3: what was left of the chunk", got, blockCaps[class], 1<<chunkBits|5)
		}
	})
	t.Run("left", func(t *testing.T) {
		// With how many elements are yet to be cut known, a chunk has
		// room for just those, whatever the arena holds: here 10, then 5
		// more where a quarter of what it holds is 2.
		var a arena[int]
		first, second, third := a.cut(4, 10), a.cut(4, 6), a.cut(2, 2)
		if first != 1<<chunkBits || second != 1<<chunkBits|4 || third != 1<<chunkBits|8 || len(a.chunks) != 2 || cap(a.chunks[1]) != 10 {
			t.Fatalf("cut() of 4, 4 and 2 of 10 = %#x, %#x, %#x in %d chunks, the last of %d want one chunk of 10",
				first, second, third, len(a.chunks)-1, cap(a.chunks[len(a.chunks)-1]))
		}
		if got := a.cut(2, 5); got != 2<<chunkBits || cap(a.chunks[2]) != 5 {
			t.Errorf("cut() of 2 of 5 = %#x in a chunk of %d want %#x in one of 5", got, cap(a.chunks[2]), 2<<chunkBits)
		}
		// No fewer than the block takes, and no more than a chunk holds.
		a.cut(3, 3)
		if got := a.cut(7, 1); got != 3<<chunkBits || cap(a.chunks[3]) != 7 {
			t.Errorf("cut() of 7 of 1 = %#x in a chunk of %d want %#x in one of 7", got, cap(a.chunks[3]), 3<<chunkBits)
		}
		if got := a.cut(1, 1<<chunkBits+5); got != 4<<chunkBits || cap(a.chunks[4]) != 1<<chunkBits {
			t.Errorf("cut() of 1 of %d = %#x in a chunk of %d want %#x in one of %d", 1<<chunkBits+5, got, cap(a.chunks[4]), 4<<chunkBits, 1<<chunkBits)
		}
		checkArena(t, &a, []*children[int]{{nodes: first, cap: 4}, {nodes: second, cap: 4}, {nodes: third, cap: 2},
			{nodes: 2 << chunkBits, cap: 2}, {nodes: 2<<chunkBits | 2, cap: 3}, {nodes: 3 << chunkBits, cap: 7}, {nodes: 4 << chunkBits, cap: 1}})
	})
	t.Run("full", func(t *testing.T) {
		// A chunk as large as they come, filled to its last element, and
		// a block at the start of the next.
		var a arena[int]
		a.extend(1<<chunkBits+1, 0)
		if len(a.chunks) != 2 || cap(a.chunks[1]) != 1<<chunkBits {
			t.Fatalf("extend() made %d chunks, the last of %d want 2, of %d", len(a.chunks), cap(a.chunks[1]), 1<<chunkBits)
		}
		var end uint32
		for i := 0; i < 1<<chunkBits/256; i++ {
			end, _ = a.alloc(c256)
		}
		start, _ := a.alloc(c256)
		if end != 2<<chunkBits-256 || start != 2<<chunkBits || len(a.chunks) != 3 || cap(a.chunks[2]) != 1<<chunkBits/4 {
			t.Fatalf("alloc() at the end of a chunk and after = %#x, %#x, the next chunk of %d want %#x, %#x and %d",
				end, start, cap(a.chunks[2]), 2<<chunkBits-256, 2<<chunkBits, 1<<chunkBits/4)
		}
		// Their indexes follow each other, but they are not next to each
		// other: released, they do not make one run.
		for _, order := range [][2]uint32{{end, start}, {start, end}} {
			a.release(order[0], 256)
			a.release(order[1], 256)
			if a.spare != order[1] || a.spareLen != 256 || len(a.free[c256]) != 1 || a.free[c256][0] != order[0] {
				t.Errorf("released %#x then %#x: spare run of %d at %#x, free %#x want of 256 at %#x, and [%#x]",
					order[0], order[1], a.spareLen, a.spare, a.free[c256], order[1], order[0])
			}
			for i := 0; i < 2; i++ {
				if got, _ := a.alloc(c256); got != end && got != start {
					t.Errorf("alloc() = %#x want one of those released", got)
				}
			}
			if a.idle != 0 {
				t.Errorf("idle = %d with all in use", a.idle)
			}
		}
	})
}

func Test_arenaCarve(t *testing.T) {
	for n := uint32(1); n <= 1024; n++ {
		var a arena[int]
		a.carve(1, n)
		// The blocks are the n elements in order, the largest first.
		at := uint32(1)
		for c := len(a.free) - 1; c >= 0; c-- {
			for _, got := range a.free[c] {
				if got != at {
					t.Fatalf("carve(1, %d): block of %d elements at %d want at %d", n, blockCaps[c], got, at)
				}
				at += uint32(blockCaps[c])
			}
		}
		if at != n+1 {
			t.Errorf("carve(1, %d) made blocks of %d elements", n, at-1)
		}
		if single := len(a.free[0]); n != 1 && single != 0 {
			t.Errorf("carve(1, %d) made %d blocks of one element", n, single)
		}
		if last := a.free[len(a.free)-1]; len(last) == 0 {
			t.Errorf("carve(1, %d) keeps free blocks of %d elements, and has none", n, blockCaps[len(a.free)-1])
		}
	}
}

func Test_arenaFull(t *testing.T) {
	// As many chunks as an index can name, none with room left.
	a := arena[int]{chunks: make([][]int, 1<<chunkBits)}
	defer func() {
		if recover() == nil {
			t.Errorf("alloc() in a full arena did not panic")
		}
	}()
	a.alloc(blockClass(1))
}

// Test_arenaRandom allocates and releases blocks at random, and checks that
// each is zero when allocated, and keeps what was written to it for as long
// as it is in use.
func Test_arenaRandom(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	var a arena[int]
	type block struct {
		ch  *children[int]
		tag int
	}
	var used []block
	check := func() {
		t.Helper()
		chs := make([]*children[int], len(used))
		for i, b := range used {
			chs[i] = b.ch
		}
		checkArena(t, &a, chs)
	}
	allocs, cut := 0, 0
	for i := 1; i <= 30000; i++ {
		// Mostly small blocks, as in a trie.
		class := uint8(r.Intn(1 + r.Intn(len(blockCaps))))
		// More releases than not for a while now and then, so the arena
		// has many free blocks to reuse and to cut up. And mostly a
		// release rather than a new chunk, but for the first few, so it
		// fills up as well.
		full := len(a.chunks) > 20 && !a.fits(class) && r.Intn(50) != 0
		if len(used) != 0 && (r.Intn(10) < 3+4*(i/5000%2) || full) {
			k := r.Intn(len(used))
			b := used[k]
			for _, e := range a.run(b.ch.nodes, int(b.ch.cap)) {
				if e != b.tag {
					t.Fatalf("block %#x holds %d want %d", b.ch.nodes, e, b.tag)
				}
			}
			a.release(b.ch.nodes, uint32(b.ch.cap))
			used[k] = used[len(used)-1]
			used = used[:len(used)-1]
			continue
		}
		// Mostly a block of a class, and now and then one cut to measure,
		// as compacting a trie leaves them, which is released like any.
		at, size := uint32(0), 1+r.Intn(1+r.Intn(40))
		if r.Intn(8) == 0 {
			at = a.cut(uint32(size), 0)
		} else {
			at, class = a.alloc(class)
			size = int(blockCaps[class])
		}
		run := a.run(at, size)
		for j := range run {
			if run[j] != 0 {
				t.Fatalf("alloc() = block %#x holding %d at %d want zero", at, run[j], j)
			}
			run[j] = i
		}
		used = append(used, block{&children[int]{nodes: at, cap: uint16(size)}, i})
		allocs++
		cut += len(run)
		if i%3000 == 0 {
			check()
		}
	}
	check()
	// The arena holds far fewer elements than were allocated, in more than a few chunks.
	if len(a.chunks) < 20 || int(a.held) > cut/4 || allocs < 10000 {
		t.Errorf("%d blocks of %d elements allocated, %d elements in %d chunks: too few to have reused many",
			allocs, cut, a.held, len(a.chunks))
	}
}
