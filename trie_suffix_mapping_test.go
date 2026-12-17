package trie

import (
	"bytes"
	"reflect"
	"testing"
)

func Test_commonSuffix(t *testing.T) {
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
		{[]byte{1, 1, 1}, []byte{0, 0, 1}, 1},
		{[]byte{1, 1, 1}, []byte{0, 1, 1}, 2},
		{[]byte{1, 1, 1}, []byte{1, 1, 1}, 3},
		{[]byte{1, 1, 1}, []byte{1, 1, 1, 1}, 3},
		{[]byte{1, 1, 1, 1}, []byte{1, 1, 1}, 3},
		{[]byte{1, 1, 2, 1}, []byte{1, 1, 1}, 1},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			if got := commonSuffix(tt.a, tt.b); got != tt.want {
				t.Errorf("commonSuffix(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
			if got := commonPrefix(reversed(tt.a), reversed(tt.b)); got != tt.want {
				t.Errorf("commonPrefix of the reversed %v, %v = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func Test_suffixMapping_put_1(t *testing.T) {
	got := rootSuffixMapping[[]byte]()
	got.put([]byte{3, 2, 1}, []byte{0})
	want1 := mappingOf(
		at(1, &tnode[[]byte]{zip: []byte{3, 2}, data: []byte{0}, has: true}),
	)

	if !reflect.DeepEqual(suffixShapeOf(got), want1) {
		t.Errorf("put() = %s, want %s", suffixShapeOf(got), want1)
	}

	got.put([]byte{5, 4, 3, 2, 1}, []byte{1})
	want2 := mappingOf(
		at(1, &tnode[[]byte]{zip: []byte{3, 2}, data: []byte{0}, has: true, mapping: mappingOf(
			at(4, &tnode[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
		)}),
	)
	if !reflect.DeepEqual(suffixShapeOf(got), want2) {
		t.Errorf("put() = %s, want %s", suffixShapeOf(got), want2)
	}
	got.put([]byte{5, 4, 2, 1}, []byte{2})
	want3 := mappingOf(
		at(1, &tnode[[]byte]{zip: []byte{2}, data: nil, mapping: mappingOf(
			at(3, &tnode[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: mappingOf(
				at(4, &tnode[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
			)}),
			at(4, &tnode[[]byte]{zip: []byte{5}, data: []byte{2}, has: true}),
		)}),
	)

	if !reflect.DeepEqual(suffixShapeOf(got), want3) {
		t.Errorf("put() = %s, want %s", suffixShapeOf(got), want3)
	}
}

func Test_suffixMapping_put_2(t *testing.T) {
	got := rootSuffixMapping[[]byte]()
	got.put([]byte{1}, []byte{0})
	want1 := mappingOf(
		at(1, &tnode[[]byte]{zip: nil, data: []byte{0}, has: true}),
	)

	if !reflect.DeepEqual(suffixShapeOf(got), want1) {
		t.Errorf("put() = %s, want %s", suffixShapeOf(got), want1)
	}

	got.put([]byte{3, 2, 1}, []byte{1})
	want2 := mappingOf(
		at(1, &tnode[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: mappingOf(
			at(2, &tnode[[]byte]{zip: []byte{3}, data: []byte{1}, has: true}),
		)}),
	)

	if !reflect.DeepEqual(suffixShapeOf(got), want2) {
		t.Errorf("put() = %s, want %s", suffixShapeOf(got), want2)
	}
	got.put([]byte{2, 1}, []byte{2})
	want3 := mappingOf(
		at(1, &tnode[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: mappingOf(
			at(2, &tnode[[]byte]{zip: nil, data: []byte{2}, has: true, mapping: mappingOf(
				at(3, &tnode[[]byte]{zip: nil, data: []byte{1}, has: true}),
			)}),
		)}),
	)

	if !reflect.DeepEqual(suffixShapeOf(got), want3) {
		t.Errorf("put() = %s, want %s", suffixShapeOf(got), want3)
	}
}

func Test_suffixMapping_get(t *testing.T) {
	got := rootSuffixMapping[[]byte]()
	got.put([]byte{3, 2, 1}, []byte{3})
	got.put([]byte{5, 4, 3, 2, 1}, []byte{5})
	got.put([]byte{1}, []byte{1})
	got.put([]byte{9, 7, 5, 4, 3, 2, 1}, []byte{9})

	current9 := mappingOf(
		at(7, &tnode[[]byte]{zip: []byte{9}, data: []byte{9}, has: true}),
	)
	current5 := mappingOf(
		at(4, &tnode[[]byte]{zip: []byte{5}, data: []byte{5}, has: true, mapping: current9}),
	)
	current3 := mappingOf(
		at(2, &tnode[[]byte]{zip: []byte{3}, data: []byte{3}, has: true, mapping: current5}),
	)
	current1 := mappingOf(
		at(1, &tnode[[]byte]{zip: nil, data: []byte{1}, has: true, mapping: current3}),
	)
	tests := []struct {
		key     []byte
		val     []byte
		current *tmapping[[]byte]
		ok      bool
	}{
		{[]byte{}, nil, nil, false},
		{[]byte{2}, nil, nil, false},
		{[]byte{1, 2}, nil, nil, false},
		{[]byte{1}, []byte{1}, current1, true},
		{[]byte{3, 1}, []byte{1}, current1, true},
		{[]byte{2, 1}, []byte{1}, current1, true},
		{[]byte{3, 2, 1}, []byte{3}, current3, true},
		{[]byte{4, 2, 1}, []byte{1}, current1, true},
		{[]byte{4, 3, 2, 1}, []byte{3}, current3, true},
		{[]byte{5, 3, 2, 1}, []byte{3}, current3, true},
		{[]byte{5, 4, 3, 2, 1}, []byte{5}, current5, true},
		{[]byte{6, 4, 3, 2, 1}, []byte{3}, current3, true},
		{[]byte{7, 5, 4, 3, 2, 1}, []byte{5}, current5, true},
		{[]byte{8, 7, 5, 4, 3, 2, 1}, []byte{5}, current5, true},
		{[]byte{9, 7, 5, 4, 3, 2, 1}, []byte{9}, current9, true},
		{[]byte{0, 9, 7, 5, 4, 3, 2, 1}, []byte{9}, current9, true},
	}
	for _, tt := range tests {
		t.Run(string(tt.key), func(t *testing.T) {
			val, current, ok := got.Get(tt.key)
			if ok != tt.ok {
				t.Errorf("Get() ok = %v, want %v", ok, tt.ok)
			}
			if !reflect.DeepEqual(suffixShapeOf(current), tt.current) {
				t.Errorf("Get() current = %s, want %s", suffixShapeOf(current), tt.current)
			}
			if !bytes.Equal(val, tt.val) {
				t.Errorf("Get() val = %v, want %v", val, tt.val)
			}
		})
	}
}
