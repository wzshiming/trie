package trie

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"
)

func ExampleTrie_Compact() {
	mt := NewTrie[string]()
	mt.Put([]byte("/api/"), "api")
	mt.Put([]byte("/api/v1/"), "v1")
	mt.Put([]byte("/static/"), "static")
	// Nothing more is put: have the trie take up as little as it can.
	mt.Compact()

	val, n, ok := mt.Get([]byte("/api/v1/users"))
	fmt.Printf("%q %d %v\n", val, n, ok)
	// Output:
	// "v1" 8 true
}

// checkCompact checks that s is as compact leaves it: the mappings, the
// blocks of nodes and the zips each in the order that a walk of the trie
// comes to them, one right after another, in chunks and bytes with no room
// for more.
func checkCompact[T any](t *testing.T, s *store[node[T]]) {
	t.Helper()
	checkStore(t, s)
	if len(s.bytes) != cap(s.bytes) {
		t.Errorf("compact: %d bytes have room for %d", len(s.bytes), cap(s.bytes))
	}
	var order []*children[node[T]]
	for c, chunk := range s.mappings.chunks {
		if len(chunk) != cap(chunk) {
			t.Errorf("compact: chunk %d of the mappings holds %d and has room for %d", c, len(chunk), cap(chunk))
		}
		for i := range chunk {
			order = append(order, &chunk[i])
		}
	}
	a := &s.nodes
	for c, chunk := range a.chunks {
		if len(chunk) != cap(chunk) {
			t.Errorf("compact: chunk %d of the nodes holds %d and has room for %d", c, len(chunk), cap(chunk))
		}
	}
	// A chunk of nodes that is not the last may end in fewer elements than
	// the next block took. Nothing else is idle.
	if ends := len(a.chunks) - 2; a.spareLen != 0 || (a.idle != 0 && int(a.idle) > 255*ends) {
		t.Errorf("compact: %d nodes are idle, %d of them spare, in %d chunks", a.idle, a.spareLen, len(a.chunks)-1)
	}

	mappings, block, zip := 0, uint32(0), uint64(0)
	var walk func(ch *children[node[T]])
	walk = func(ch *children[node[T]]) {
		if ch.cap != ch.len {
			t.Errorf("compact: a block has room for %d children and holds %d", ch.cap, ch.len)
		}
		// Right after the block before, or at the start of the next chunk.
		if next := (block>>chunkBits + 1) << chunkBits; ch.nodes != block && ch.nodes != next {
			t.Errorf("compact: a block is at %#x want %#x or %#x", ch.nodes, block, next)
		}
		block = ch.nodes + uint32(ch.len)
		run := a.run(ch.nodes, int(ch.len))
		for i := range run {
			n := &run[i]
			if n.zip != zip {
				t.Errorf("compact: a zip is at %d want %d", n.zip, zip)
			}
			zip += uint64(n.zipLen)
			if n.mapping == 0 {
				continue
			}
			below := s.mappings.at(n.mapping)
			if mappings >= len(order) || below != order[mappings] {
				t.Fatalf("compact: mapping %#x is not the one after the mapping before", n.mapping)
			}
			mappings++
			walk(below)
		}
	}
	if s.root.len == 0 {
		if !reflect.DeepEqual(*s, store[node[T]]{}) {
			t.Errorf("compact: a store with no nodes is not empty: %+v", *s)
		}
		return
	}
	block = 1 << chunkBits
	walk(&s.root)
	if zip != uint64(len(s.bytes)) || mappings != len(order) || mappings != int(s.mappings.len) {
		t.Errorf("compact: the walk came to %d bytes and %d mappings of %d and %d (len %d)",
			zip, mappings, len(s.bytes), len(order), s.mappings.len)
	}
}

// room returns how many bytes the bytes and the chunks of s have room for.
func room[T any](s *store[node[T]]) int {
	var n node[T]
	var ch children[node[T]]
	room := cap(s.bytes)
	for _, chunk := range s.mappings.chunks {
		room += cap(chunk) * int(reflect.TypeOf(ch).Size())
	}
	for _, chunk := range s.nodes.chunks {
		room += cap(chunk) * int(reflect.TypeOf(n).Size())
	}
	return room
}

// entries returns what All yields.
func entries(mt *Trie[int]) (keys []string, vals []int) {
	mt.All()(func(k []byte, v int) bool {
		keys, vals = append(keys, string(k)), append(vals, v)
		return true
	})
	return keys, vals
}

func TestTrie_Compact(t *testing.T) {
	long := bytes.Repeat([]byte("long/"), 2*maxZip/5+100)
	tests := []struct {
		name string
		keys [][]byte
	}{
		{"empty", nil},
		{"one key", [][]byte{[]byte("a")}},
		{"one long key", [][]byte{long}},
		{"nested", [][]byte{[]byte("a"), []byte("ab"), []byte("abc"), []byte("abd"), []byte("b")}},
		{"paths", pathKeys(1000)},
		{"shuffled paths", shuffledKeys(pathKeys(3000))},
		// Chains of nodes, for the keys longer than a node compresses.
		{"long keys", [][]byte{long, long[:maxZip+7], long[:100], append(long[:maxZip:maxZip], "other"...), []byte("short")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mt := pathTrie(tt.keys)
			keys, vals := entries(mt)
			str, size, depth, built := mt.String(), mt.Size(), mt.Depth(), room(&mt.store)

			mt.Compact()
			checkCompact(t, &mt.store)
			if gotKeys, gotVals := entries(mt); !reflect.DeepEqual(gotKeys, keys) || !reflect.DeepEqual(gotVals, vals) {
				t.Fatalf("after Compact() All() yields %d keys want the %d before it, with their values", len(gotKeys), len(keys))
			}
			if mt.String() != str || mt.Size() != size || mt.Depth() != depth {
				t.Errorf("after Compact() Size(), Depth() = %d, %d want %d, %d, and the same String()", mt.Size(), mt.Depth(), size, depth)
			}
			for i, k := range tt.keys {
				if val, n, ok := mt.Get(k); !ok || n != len(k) || !bytes.Equal(tt.keys[val], k) {
					t.Fatalf("after Compact() Get(key %d) = %d, %d, %v want a value of the key, %d, true", i, val, n, ok, len(k))
				}
			}
			if got := room(&mt.store); got > built {
				t.Errorf("Compact() left room for %d bytes want no more than the %d before", got, built)
			}

			// A compact trie is left as it is.
			was := mt.store
			mt.Compact()
			checkCompact(t, &mt.store)
			if !reflect.DeepEqual(mt.store, was) {
				t.Errorf("Compact() of a compact trie changed it")
			}

			// And it takes more keys like any other: one that splits a
			// node, where there is one, and ones that add to full blocks.
			more := [][]byte{[]byte("a/new"), []byte("/api/v0/users/7/other"), []byte("lo"), []byte("zzz")}
			for i, k := range more {
				mt.Put(k, len(tt.keys)+i)
			}
			checkStore(t, &mt.store)
			all := append(append([][]byte(nil), tt.keys...), more...)
			for i, k := range all {
				if val, n, ok := mt.Get(k); !ok || n != len(k) || !bytes.Equal(all[val], k) {
					t.Fatalf("after Compact() and Put() Get(key %d) = %d, %d, %v want a value of the key, %d, true", i, val, n, ok, len(k))
				}
			}
			mt.Compact()
			checkCompact(t, &mt.store)
			if gotKeys, _ := entries(mt); len(gotKeys) != mt.Size() {
				t.Errorf("after Put() and Compact() All() yields %d keys want %d", len(gotKeys), mt.Size())
			}
		})
	}
}

func TestSuffixTrie_Compact(t *testing.T) {
	keys := shuffledKeys(pathKeys(2000))
	mt := NewSuffixTrie[int]()
	mirror := NewTrie[int]()
	for i, k := range keys {
		mt.Put(k, i)
		mirror.Put(reversed(k), i)
	}
	gotKeys, gotVals := suffixAll(mt)
	str, built := mt.String(), room(&mt.store)

	mt.Compact()
	checkCompact(t, &mt.store)
	if k, v := suffixAll(mt); !reflect.DeepEqual(k, gotKeys) || !reflect.DeepEqual(v, gotVals) {
		t.Fatalf("after Compact() All() yields %d keys want the %d before it, with their values", len(k), len(gotKeys))
	}
	if mt.String() != str || mt.Size() != len(keys) {
		t.Errorf("after Compact() Size() = %d want %d, and the same String()", mt.Size(), len(keys))
	}
	if got := room(&mt.store); got >= built {
		t.Errorf("Compact() left room for %d bytes want fewer than the %d before", got, built)
	}
	// Compacting does to it what it does to the trie of the reversed keys.
	mirror.Compact()
	if !mirrored(shapeOf(mirror.mapping()), suffixShapeOf(mt.mapping())) {
		t.Fatalf("after Compact() mapping = %s want the mirror image of %s", mt, mirror)
	}
	for i, k := range keys {
		if val, n, ok := mt.Get(k); !ok || n != len(k) || val != i {
			t.Fatalf("after Compact() Get(%q) = %d, %d, %v want %d, %d, true", k, val, n, ok, i, len(k))
		}
	}
	mt.Put([]byte("another/profile"), len(keys))
	checkStore(t, &mt.store)
	if val, _, ok := mt.Get([]byte("another/profile")); !ok || val != len(keys) {
		t.Errorf("after Compact() and Put() Get() = %d, %v want %d, true", val, ok, len(keys))
	}
}

// Test_compactChunks compacts a trie with more nodes than a chunk holds, all
// in blocks of 3, which leaves one element over at the end of a full chunk.
func Test_compactChunks(t *testing.T) {
	const depth = 10
	mt := NewTrie[int]()
	key := make([]byte, depth)
	var put func(at int)
	put = func(at int) {
		if at == depth {
			mt.Put(key, mt.Size())
			return
		}
		for _, c := range []byte("abc") {
			key[at] = c
			put(at + 1)
		}
	}
	put(0)
	blocks := (mt.Size() - 1) / 2
	if 3*blocks <= 1<<chunkBits {
		t.Fatalf("%d blocks of 3 nodes fit in a chunk", blocks)
	}

	mt.Compact()
	checkCompact(t, &mt.store)
	a := &mt.store.nodes
	want := []int{0, 1 << chunkBits, 3*blocks - (1<<chunkBits - 1)}
	var got []int
	for _, chunk := range a.chunks {
		got = append(got, cap(chunk))
	}
	if !reflect.DeepEqual(got, want) || a.idle != 1 || int(a.held) != 3*blocks+1 {
		t.Errorf("chunks of %v with %d of %d elements idle want %v with 1 of %d", got, a.idle, a.held, want, 3*blocks+1)
	}
	if n := mt.Size(); n != 59049 {
		t.Fatalf("Size() = %d want 59049", n)
	}
	i := 0
	mt.All()(func(k []byte, v int) bool {
		if v != i {
			t.Fatalf("All() yields %q = %d want %d", k, v, i)
		}
		i++
		return true
	})
	// The element left over is there for a block that fits it: that of
	// the first child of a node that had none.
	mt.Put([]byte("d"), i)
	mt.Put([]byte("aaaaaaaaaad"), i+1)
	checkStore(t, &mt.store)
	if val, _, ok := mt.Get([]byte("aaaaaaaaaad")); !ok || val != i+1 {
		t.Errorf("after Compact() and Put() Get() = %d, %v want %d, true", val, ok, i+1)
	}
	m := mt.mapping()
	for i := 0; i < depth; i++ {
		m = m.below(m.child(m.store, 'a'))
	}
	if m.nodes != 1<<chunkBits|chunkMask {
		t.Errorf("the block of the new child is at %#x want %#x, the end of the first chunk", m.nodes, 1<<chunkBits|chunkMask)
	}
}
