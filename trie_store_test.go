package trie

import (
	"bytes"
	"math"
	"testing"
)

func Test_slab(t *testing.T) {
	var s slab[int]
	var got []*int
	for i := 1; i <= 5<<slabShift; i++ {
		n, p := s.add()
		if n != uint32(i) || *p != 0 {
			t.Fatalf("add() = %d, %d want %d, 0", n, *p, i)
		}
		*p = i
		got = append(got, p)
	}
	// Elements added later must leave the earlier ones where they are.
	for i, p := range got {
		if q := s.at(uint32(i + 1)); q != p || *q != i+1 {
			t.Fatalf("at(%d) = %p holding %d want %p holding %d", i+1, q, *q, p, i+1)
		}
	}
	for c, chunk := range s.chunks {
		want := 1 << slabShift
		if c < slabShift {
			want = 1 << c
		}
		if len(chunk) != want || cap(chunk) != want {
			t.Errorf("chunk %d has len %d, cap %d want %d", c, len(chunk), cap(chunk), want)
		}
	}
}

func Test_slabLocate(t *testing.T) {
	// Numbers fill each chunk in turn, from its start.
	var c, off uint32
	for i := uint32(1); i < 8<<slabShift; i++ {
		if gc, goff := slabLocate(i); gc != c || goff != off {
			t.Fatalf("slabLocate(%d) = %d, %d want %d, %d", i, gc, goff, c, off)
		}
		off++
		if size := uint32(1) << slabShift; off == size || c < slabShift && off == 1<<c {
			c, off = c+1, 0
		}
	}
	last := uint32(math.MaxUint32) - 2<<slabShift
	if c, off := slabLocate(math.MaxUint32); c != slabShift+1+last>>slabShift || off != 1<<slabShift-1 {
		t.Errorf("slabLocate(MaxUint32) = %d, %d want %d, %d", c, off, slabShift+1+last>>slabShift, 1<<slabShift-1)
	}
}

func Test_slabFull(t *testing.T) {
	s := slab[int]{len: math.MaxUint32}
	defer func() {
		if recover() == nil {
			t.Errorf("add() to a full slab did not panic")
		}
	}()
	s.add()
}

func Test_storeAddBytes(t *testing.T) {
	var s store[Mapping[int]]
	offs := []uint64{s.addBytes([]byte("abc")), s.addBytes(nil), s.addBytes([]byte("de"))}
	if offs[0] != 0 || offs[1] != 3 || offs[2] != 3 || !bytes.Equal(s.bytes, []byte("abcde")) {
		t.Errorf("addBytes() = %v, bytes %q want [0 3 3], %q", offs, s.bytes, "abcde")
	}
}
