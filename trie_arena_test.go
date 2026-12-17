package trie

import (
	"bytes"
	"testing"
	"unsafe"
)

func Test_arenaBytes(t *testing.T) {
	var a arena[byte]
	if got := a.clone(nil); got != nil {
		t.Errorf("clone(nil) = %v want nil", got)
	}
	if got := a.clone([]byte{}); got != nil {
		t.Errorf("clone([]byte{}) = %v want nil", got)
	}

	const own = arenaChunkMax/4 + 1
	var copies [][]byte
	for n := 1; n <= own+1; n++ {
		src := bytes.Repeat([]byte{byte(n)}, n)
		got := a.clone(src)
		if !bytes.Equal(got, src) || cap(got) != n {
			t.Fatalf("clone(%d bytes) = len %d cap %d want len and cap %d", n, len(got), cap(got), n)
		}
		src[0]++
		copies = append(copies, got)
	}
	if cap(a.chunk) != arenaChunkMax {
		t.Errorf("cap(chunk) = %d want %d", cap(a.chunk), arenaChunkMax)
	}
	// Appending to a copy must not overwrite the copy carved after it.
	_ = append(copies[0], 0xff)
	for i, got := range copies {
		n := i + 1
		if want := bytes.Repeat([]byte{byte(n)}, n); !bytes.Equal(got, want) {
			t.Fatalf("copy of %d bytes changed to %v", n, got)
		}
	}
}

func Test_arenaBytesChunkFitsCopy(t *testing.T) {
	var a arena[byte]
	a.clone([]byte{1})
	src := bytes.Repeat([]byte{2}, arenaChunkMax/4)
	if got := a.clone(src); !bytes.Equal(got, src) || cap(a.chunk) != len(src) {
		t.Errorf("clone(%d bytes) after a small one: cap(chunk) = %d want %d", len(src), cap(a.chunk), len(src))
	}
}

func Test_arenaMappings(t *testing.T) {
	var a arena[Mapping[int]]
	size := int(unsafe.Sizeof(Mapping[int]{}))
	var got []*Mapping[int]
	for i := 0; i < 1000; i++ {
		m := a.new()
		if m.bitmap != ([4]uint64{}) || m.nodes != nil {
			t.Fatalf("new() #%d = %v want a zero Mapping", i, m)
		}
		m.setChild(byte(i), node[int]{data: i})
		got = append(got, m)
	}
	if want := arenaChunkMax / size; cap(a.chunk) != want {
		t.Errorf("cap(chunk) = %d want %d", cap(a.chunk), want)
	}
	// Mappings carved later must leave the earlier ones where they are.
	for i, m := range got {
		if n := m.child(byte(i)); n == nil || n.data != i || len(m.nodes) != 1 {
			t.Fatalf("mapping #%d = %v want one child with data %d", i, m, i)
		}
	}
}

func Test_arenaLargeElements(t *testing.T) {
	var a arena[[arenaChunkMax/4 + 1]byte]
	p, q := a.new(), a.new()
	if p == q || a.chunk != nil {
		t.Errorf("new() of elements larger than a quarter chunk: distinct %v, chunk %v want true, nil", p != q, a.chunk)
	}
}

func Test_arenaZeroSizeElements(t *testing.T) {
	var a arena[struct{}]
	if got := a.alloc(3); len(got) != 3 || cap(got) != 3 {
		t.Errorf("alloc(3) of zero-size elements = len %d cap %d want 3, 3", len(got), cap(got))
	}
}
