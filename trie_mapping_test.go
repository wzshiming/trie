package trie

import (
	"bytes"
	"reflect"
	"testing"
)

func Test_commonPrefix(t *testing.T) {
	tests := []struct {
		a    []byte
		b    []byte
		want int
	}{
		{[]byte{}, []byte{}, 0},
		{[]byte{}, []byte{1}, 0},
		{[]byte{1}, []byte{1}, 1},
		{[]byte{1}, []byte{0}, 0},
		{[]byte{1, 1, 1}, []byte{0, 0, 0}, 0},
		{[]byte{1, 1, 1}, []byte{1, 0, 0}, 1},
		{[]byte{1, 1, 1}, []byte{1, 1, 0}, 2},
		{[]byte{1, 1, 1}, []byte{1, 1, 1}, 3},
		{[]byte{1, 1, 1}, []byte{1, 1, 1, 1}, 3},
		{[]byte{1, 1, 1, 1}, []byte{1, 1, 1}, 3},
		{[]byte{1, 2, 1, 1}, []byte{1, 1, 1}, 1},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			if got := commonPrefix(tt.a, tt.b); got != tt.want {
				t.Errorf("commonPrefix(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func Test_mapping_put_1(t *testing.T) {
	got := rootMapping[[]byte]()
	got.put([]byte{1, 2, 3}, []byte{0})
	want1 := mappingOf(
		at(1, &tnode[[]byte]{zip: []byte{2, 3}, data: []byte{0}, has: true}),
	)

	if !reflect.DeepEqual(shapeOf(got), want1) {
		t.Errorf("put() = %s, want %s", shapeOf(got), want1)
	}

	got.put([]byte{1, 2, 3, 4, 5}, []byte{1})
	want2 := mappingOf(
		at(1, &tnode[[]byte]{zip: []byte{2, 3}, data: []byte{0}, has: true, mapping: mappingOf(
			at(4, &tnode[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
		)}),
	)
	if !reflect.DeepEqual(shapeOf(got), want2) {
		t.Errorf("put() = %s, want %s", shapeOf(got), want2)
	}
	got.put([]byte{1, 2, 4, 5}, []byte{2})
	want3 := mappingOf(
		at(1, &tnode[[]byte]{zip: []byte{2}, data: nil, mapping: mappingOf(
			at(3, &tnode[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: mappingOf(
				at(4, &tnode[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
			)}),
			at(4, &tnode[[]byte]{zip: []byte{5}, data: []byte{2}, has: true}),
		)}),
	)

	if !reflect.DeepEqual(shapeOf(got), want3) {
		t.Errorf("put() = %s, want %s", shapeOf(got), want3)
	}
}

func Test_mapping_put_2(t *testing.T) {
	got := rootMapping[[]byte]()
	got.put([]byte{1}, []byte{0})
	want1 := mappingOf(
		at(1, &tnode[[]byte]{zip: nil, data: []byte{0}, has: true}),
	)

	if !reflect.DeepEqual(shapeOf(got), want1) {
		t.Errorf("put() = %s, want %s", shapeOf(got), want1)
	}

	got.put([]byte{1, 2, 3}, []byte{1})
	want2 := mappingOf(
		at(1, &tnode[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: mappingOf(
			at(2, &tnode[[]byte]{zip: []byte{3}, data: []byte{1}, has: true}),
		)}),
	)

	if !reflect.DeepEqual(shapeOf(got), want2) {
		t.Errorf("put() = %s, want %s", shapeOf(got), want2)
	}
	got.put([]byte{1, 2}, []byte{2})
	want3 := mappingOf(
		at(1, &tnode[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: mappingOf(
			at(2, &tnode[[]byte]{zip: nil, data: []byte{2}, has: true, mapping: mappingOf(
				at(3, &tnode[[]byte]{zip: nil, data: []byte{1}, has: true}),
			)}),
		)}),
	)

	if !reflect.DeepEqual(shapeOf(got), want3) {
		t.Errorf("put() = %s, want %s", shapeOf(got), want3)
	}
}

func Test_mapping_get(t *testing.T) {
	mt := NewTrie[[]byte]()
	got := mt.mapping()
	got.put([]byte{1, 2, 3}, []byte{3})
	got.put([]byte{1, 2, 3, 4, 5}, []byte{5})
	got.put([]byte{1, 2, 3, 4, 5, 6}, []byte{6})
	got.put([]byte{1}, []byte{1})
	got.put([]byte{1, 2, 3, 4, 5, 6, 7, 8}, []byte{8})
	got.put([]byte{1, 2, 3, 4, 5, 6, 7, 9, 9}, []byte{9})

	// mN is the mapping that holds the node where the key of length N ends.
	m7 := mappingOf(
		at(7, &tnode[[]byte]{zip: nil, mapping: mappingOf(
			at(8, &tnode[[]byte]{zip: nil, data: []byte{8}, has: true}),
			at(9, &tnode[[]byte]{zip: []byte{9}, data: []byte{9}, has: true}),
		)}),
	)
	m6 := mappingOf(
		at(6, &tnode[[]byte]{zip: nil, data: []byte{6}, has: true, mapping: m7}),
	)
	m5 := mappingOf(
		at(4, &tnode[[]byte]{zip: []byte{5}, data: []byte{5}, has: true, mapping: m6}),
	)
	m3 := mappingOf(
		at(2, &tnode[[]byte]{zip: []byte{3}, data: []byte{3}, has: true, mapping: m5}),
	)
	m1 := mappingOf(
		at(1, &tnode[[]byte]{zip: nil, data: []byte{1}, has: true, mapping: m3}),
	)
	if !reflect.DeepEqual(shapeOf(got), m1) {
		t.Errorf("put() = %s, want %s", shapeOf(got), m1)
	}
	tests := []struct {
		key       []byte
		defaulted []byte
		val       []byte
		ok        bool
		more      bool
	}{
		{[]byte{}, nil, nil, false, false},
		{[]byte{2}, nil, nil, false, false},
		{[]byte{1}, nil, []byte{1}, true, true},
		{[]byte{1, 3}, nil, []byte{1}, true, false},
		{[]byte{1, 2}, nil, []byte{1}, true, true},
		{[]byte{1, 2, 3}, nil, []byte{3}, true, true},
		{[]byte{1, 2, 4}, nil, []byte{1}, true, false},
		{[]byte{1, 2, 3, 4}, nil, []byte{3}, true, true},
		{[]byte{1, 2, 3, 5}, nil, []byte{3}, true, false},
		{[]byte{1, 2, 3, 4, 5}, nil, []byte{5}, true, true},
		{[]byte{1, 2, 3, 4, 6}, nil, []byte{3}, true, false},
		{[]byte{1, 2, 3, 4, 5, 6}, nil, []byte{6}, true, true},
		{[]byte{1, 2, 3, 4, 5, 7}, nil, []byte{5}, true, false},
		{[]byte{1, 2, 3, 4, 5, 6, 7}, nil, []byte{6}, true, true},
		{[]byte{1, 2, 3, 4, 5, 6, 8}, nil, []byte{6}, true, false},
		{[]byte{1, 2, 3, 4, 5, 6, 7, 8}, nil, []byte{8}, true, false},
		{[]byte{1, 2, 3, 4, 5, 6, 7, 8, 9}, nil, []byte{8}, true, false},
		{[]byte{1, 2, 3, 4, 5, 6, 7, 9, 9}, nil, []byte{9}, true, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.key), func(t *testing.T) {
			val, n, ok := mt.Get(tt.key)
			if ok != tt.ok {
				t.Errorf("Get() ok = %v, want %v", ok, tt.ok)
			}
			if !bytes.Equal(val, tt.val) {
				t.Errorf("Get() val = %v, want %v", val, tt.val)
			}
			// Each value is one byte, the length of the key it was put with.
			wantN := 0
			if tt.ok {
				wantN = int(tt.val[0])
			}
			if n != wantN {
				t.Errorf("Get() n = %d, want %d", n, wantN)
			}
			if len(tt.key) == 0 {
				return
			}
			c := cursor[[]byte]{m: got}
			c.feed(tt.key)
			if c.found != tt.ok || !bytes.Equal(c.val, tt.val) || c.more() != tt.more {
				t.Errorf("cursor = %v, %v, more %v want %v, %v, more %v", c.val, c.found, c.more(), tt.val, tt.ok, tt.more)
			}
		})
	}
}
