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

type suffixMappingChild[T any] struct {
	c byte
	n *suffixNode[T]
}

func suffixAt[T any](c byte, n *suffixNode[T]) suffixMappingChild[T] {
	return suffixMappingChild[T]{c, n}
}

func suffixMappingOf[T any](children ...suffixMappingChild[T]) *SuffixMapping[T] {
	var m SuffixMapping[T]
	for _, child := range children {
		m.setChild(child.c, *child.n)
	}
	return &m
}

// mirrored reports whether s is the mirror image of m:
// the same nodes with the same data, each zip reversed.
func mirrored(m *Mapping[int], s *SuffixMapping[int]) bool {
	if m == nil || s == nil {
		return m == nil && s == nil
	}
	if m.bitmap != s.bitmap || len(m.nodes) != len(s.nodes) {
		return false
	}
	for i, n := range m.nodes {
		sn := s.nodes[i]
		if n.has != sn.has || n.data != sn.data || !bytes.Equal(reversed(n.zip), sn.zip) || !mirrored(n.mapping, sn.mapping) {
			return false
		}
	}
	return true
}

func Test_suffixMapping_put_1(t *testing.T) {
	got := &SuffixMapping[[]byte]{}
	var arena trieArena[SuffixMapping[[]byte]]
	got.put([]byte{3, 2, 1}, []byte{0}, &arena)
	want1 := suffixMappingOf(
		suffixAt(1, &suffixNode[[]byte]{zip: []byte{3, 2}, data: []byte{0}, has: true}),
	)

	if !reflect.DeepEqual(got, want1) {
		t.Errorf("put() = %s, want %s", got, want1)
	}

	got.put([]byte{5, 4, 3, 2, 1}, []byte{1}, &arena)
	want2 := suffixMappingOf(
		suffixAt(1, &suffixNode[[]byte]{zip: []byte{3, 2}, data: []byte{0}, has: true, mapping: suffixMappingOf(
			suffixAt(4, &suffixNode[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
		)}),
	)
	if !reflect.DeepEqual(got, want2) {
		t.Errorf("put() = %s, want %s", got, want2)
	}
	got.put([]byte{5, 4, 2, 1}, []byte{2}, &arena)
	want3 := suffixMappingOf(
		suffixAt(1, &suffixNode[[]byte]{zip: []byte{2}, data: nil, mapping: suffixMappingOf(
			suffixAt(3, &suffixNode[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: suffixMappingOf(
				suffixAt(4, &suffixNode[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
			)}),
			suffixAt(4, &suffixNode[[]byte]{zip: []byte{5}, data: []byte{2}, has: true}),
		)}),
	)

	if !reflect.DeepEqual(got, want3) {
		t.Errorf("put() = %s, want %s", got, want3)
	}
}

func Test_suffixMapping_put_2(t *testing.T) {
	got := &SuffixMapping[[]byte]{}
	var arena trieArena[SuffixMapping[[]byte]]
	got.put([]byte{1}, []byte{0}, &arena)
	want1 := suffixMappingOf(
		suffixAt(1, &suffixNode[[]byte]{zip: nil, data: []byte{0}, has: true}),
	)

	if !reflect.DeepEqual(got, want1) {
		t.Errorf("put() = %s, want %s", got, want1)
	}

	got.put([]byte{3, 2, 1}, []byte{1}, &arena)
	want2 := suffixMappingOf(
		suffixAt(1, &suffixNode[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: suffixMappingOf(
			suffixAt(2, &suffixNode[[]byte]{zip: []byte{3}, data: []byte{1}, has: true}),
		)}),
	)

	if !reflect.DeepEqual(got, want2) {
		t.Errorf("put() = %s, want %s", got, want2)
	}
	got.put([]byte{2, 1}, []byte{2}, &arena)
	want3 := suffixMappingOf(
		suffixAt(1, &suffixNode[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: suffixMappingOf(
			suffixAt(2, &suffixNode[[]byte]{zip: nil, data: []byte{2}, has: true, mapping: suffixMappingOf(
				suffixAt(3, &suffixNode[[]byte]{zip: nil, data: []byte{1}, has: true}),
			)}),
		)}),
	)

	if !reflect.DeepEqual(got, want3) {
		t.Errorf("put() = %s, want %s", got, want3)
	}
}

func Test_suffixMapping_get(t *testing.T) {
	got := &SuffixMapping[[]byte]{}
	var arena trieArena[SuffixMapping[[]byte]]
	got.put([]byte{3, 2, 1}, []byte{3}, &arena)
	got.put([]byte{5, 4, 3, 2, 1}, []byte{5}, &arena)
	got.put([]byte{1}, []byte{1}, &arena)
	got.put([]byte{9, 7, 5, 4, 3, 2, 1}, []byte{9}, &arena)

	current9 := suffixMappingOf(
		suffixAt(7, &suffixNode[[]byte]{zip: []byte{9}, data: []byte{9}, has: true}),
	)
	current5 := suffixMappingOf(
		suffixAt(4, &suffixNode[[]byte]{zip: []byte{5}, data: []byte{5}, has: true, mapping: current9}),
	)
	current3 := suffixMappingOf(
		suffixAt(2, &suffixNode[[]byte]{zip: []byte{3}, data: []byte{3}, has: true, mapping: current5}),
	)
	current1 := suffixMappingOf(
		suffixAt(1, &suffixNode[[]byte]{zip: nil, data: []byte{1}, has: true, mapping: current3}),
	)
	tests := []struct {
		key     []byte
		val     []byte
		current *SuffixMapping[[]byte]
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
			if !reflect.DeepEqual(current, tt.current) {
				t.Errorf("Get() current = %v, want %v", current, tt.current)
			}
			if !bytes.Equal(val, tt.val) {
				t.Errorf("Get() val = %v, want %v", val, tt.val)
			}
		})
	}
}
