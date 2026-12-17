package trie

import (
	"bytes"
	"math/rand"
	"reflect"
	"testing"
)

func Test_bytesDiff(t *testing.T) {
	tests := []struct {
		a    []byte
		b    []byte
		want int
	}{
		{[]byte{}, []byte{}, -1},
		{[]byte{1}, []byte{1}, -1},
		{[]byte{1}, []byte{0}, 0},
		{[]byte{1, 1, 1}, []byte{0, 0, 0}, 0},
		{[]byte{1, 1, 1}, []byte{1, 0, 0}, 1},
		{[]byte{1, 1, 1}, []byte{1, 1, 0}, 2},
		{[]byte{1, 1, 1}, []byte{1, 1, 1}, -1},
		{[]byte{1, 1, 1}, []byte{1, 1, 1, 1}, 3},
		{[]byte{1, 1, 1, 1}, []byte{1, 1, 1}, 3},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			if got := bytesDiff(tt.a, tt.b); got != tt.want {
				t.Errorf("bytesDiff() = %v, want %v", got, tt.want)
			}
		})
	}
}

type mappingChild[T any] struct {
	c byte
	n *node[T]
}

func at[T any](c byte, n *node[T]) mappingChild[T] {
	return mappingChild[T]{c, n}
}

func mappingOf[T any](children ...mappingChild[T]) *Mapping[T] {
	var m Mapping[T]
	for _, child := range children {
		m.setChild(child.c, child.n)
	}
	return &m
}

func Test_mapping_children(t *testing.T) {
	order := rand.New(rand.NewSource(1)).Perm(256)
	nodes := make([]*node[int], 256)
	var m Mapping[int]
	for i, c := range order {
		nodes[c] = &node[int]{data: c}
		m.setChild(byte(c), nodes[c])
		if got := len(m.children); got != i+1 {
			t.Fatalf("len(children) = %d want %d", got, i+1)
		}
		for _, d := range order[:i+1] {
			if got := m.child(byte(d)); got != nodes[d] {
				t.Fatalf("after %d inserts child(%d) = %v want %v", i+1, d, got, nodes[d])
			}
		}
		for _, d := range order[i+1:] {
			if got := m.child(byte(d)); got != nil {
				t.Fatalf("after %d inserts child(%d) = %v want nil", i+1, d, got)
			}
		}
	}
	next := 0
	all := m.each(func(c byte, n *node[int]) bool {
		if int(c) != next || n != nodes[c] {
			t.Errorf("each() = %d, %v want %d, %v", c, n, next, nodes[next])
		}
		next++
		return true
	})
	if next != 256 || !all {
		t.Errorf("each() visited %d children and returned %v want 256, true", next, all)
	}
	visited := 0
	all = m.each(func(c byte, n *node[int]) bool {
		visited++
		return c != 100
	})
	if visited != 101 || all {
		t.Errorf("each() stopping at 100 visited %d children and returned %v want 101, false", visited, all)
	}
	replaced := &node[int]{data: -1}
	m.setChild(200, replaced)
	if got := m.child(200); got != replaced || len(m.children) != 256 {
		t.Errorf("replace: child(200) = %v, len = %d want %v, 256", got, len(m.children), replaced)
	}
}

func Test_mapping_put_1(t *testing.T) {
	got := &Mapping[[]byte]{}
	got.put([]byte{1, 2, 3}, []byte{0})
	want1 := mappingOf(
		at(1, &node[[]byte]{zip: []byte{2, 3}, data: []byte{0}, has: true}),
	)

	if !reflect.DeepEqual(got, want1) {
		t.Errorf("put() = %s, want %s", got, want1)
	}

	got.put([]byte{1, 2, 3, 4, 5}, []byte{1})
	want2 := mappingOf(
		at(1, &node[[]byte]{zip: []byte{2, 3}, data: []byte{0}, has: true, mapping: mappingOf(
			at(4, &node[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
		)}),
	)
	if !reflect.DeepEqual(got, want2) {
		t.Errorf("put() = %s, want %s", got, want2)
	}
	got.put([]byte{1, 2, 4, 5}, []byte{2})
	want3 := mappingOf(
		at(1, &node[[]byte]{zip: []byte{2}, data: nil, mapping: mappingOf(
			at(3, &node[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: mappingOf(
				at(4, &node[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
			)}),
			at(4, &node[[]byte]{zip: []byte{5}, data: []byte{2}, has: true}),
		)}),
	)

	if !reflect.DeepEqual(got, want3) {
		t.Errorf("put() = %s, want %s", got, want3)
	}
}

func Test_mapping_put_2(t *testing.T) {
	got := &Mapping[[]byte]{}
	got.put([]byte{1}, []byte{0})
	want1 := mappingOf(
		at(1, &node[[]byte]{zip: nil, data: []byte{0}, has: true}),
	)

	if !reflect.DeepEqual(got, want1) {
		t.Errorf("put() = %s, want %s", got, want1)
	}

	got.put([]byte{1, 2, 3}, []byte{1})
	want2 := mappingOf(
		at(1, &node[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: mappingOf(
			at(2, &node[[]byte]{zip: []byte{3}, data: []byte{1}, has: true}),
		)}),
	)

	if !reflect.DeepEqual(got, want2) {
		t.Errorf("put() = %s, want %s", got, want2)
	}
	got.put([]byte{1, 2}, []byte{2})
	want3 := mappingOf(
		at(1, &node[[]byte]{zip: nil, data: []byte{0}, has: true, mapping: mappingOf(
			at(2, &node[[]byte]{zip: nil, data: []byte{2}, has: true, mapping: mappingOf(
				at(3, &node[[]byte]{zip: nil, data: []byte{1}, has: true}),
			)}),
		)}),
	)

	if !reflect.DeepEqual(got, want3) {
		t.Errorf("put() = %s, want %s", got, want3)
	}
}

func Test_mapping_get(t *testing.T) {
	got := &Mapping[[]byte]{}
	got.put([]byte{1, 2, 3}, []byte{3})
	got.put([]byte{1, 2, 3, 4, 5}, []byte{5})
	got.put([]byte{1, 2, 3, 4, 5, 6}, []byte{6})
	got.put([]byte{1}, []byte{1})
	got.put([]byte{1, 2, 3, 4, 5, 6, 7, 8}, []byte{8})
	got.put([]byte{1, 2, 3, 4, 5, 6, 7, 9, 9}, []byte{9})

	current7 := mappingOf(
		at(7, &node[[]byte]{zip: nil, mapping: mappingOf(
			at(8, &node[[]byte]{zip: nil, data: []byte{8}, has: true}),
			at(9, &node[[]byte]{zip: []byte{9}, data: []byte{9}, has: true}),
		)}),
	)
	current6 := mappingOf(
		at(6, &node[[]byte]{zip: nil, data: []byte{6}, has: true, mapping: current7}),
	)
	current5 := mappingOf(
		at(4, &node[[]byte]{zip: []byte{5}, data: []byte{5}, has: true, mapping: current6}),
	)
	current3 := mappingOf(
		at(2, &node[[]byte]{zip: []byte{3}, data: []byte{3}, has: true, mapping: current5}),
	)
	current1 := mappingOf(
		at(1, &node[[]byte]{zip: nil, data: []byte{1}, has: true, mapping: current3}),
	)
	tests := []struct {
		key       []byte
		defaulted []byte
		val       []byte
		current   *Mapping[[]byte]
		ok        bool
		more      bool
	}{
		{[]byte{}, nil, nil, nil, false, false},
		{[]byte{2}, nil, nil, nil, false, false},
		{[]byte{1}, nil, []byte{1}, current1, true, true},
		{[]byte{1, 3}, nil, []byte{1}, current1, true, false},
		{[]byte{1, 2}, nil, []byte{1}, current1, true, true},
		{[]byte{1, 2, 3}, nil, []byte{3}, current3, true, true},
		{[]byte{1, 2, 4}, nil, []byte{1}, current1, true, false},
		{[]byte{1, 2, 3, 4}, nil, []byte{3}, current3, true, true},
		{[]byte{1, 2, 3, 5}, nil, []byte{3}, current3, true, false},
		{[]byte{1, 2, 3, 4, 5}, nil, []byte{5}, current5, true, true},
		{[]byte{1, 2, 3, 4, 6}, nil, []byte{3}, current3, true, false},
		{[]byte{1, 2, 3, 4, 5, 6}, nil, []byte{6}, current6, true, true},
		{[]byte{1, 2, 3, 4, 5, 7}, nil, []byte{5}, current5, true, false},
		{[]byte{1, 2, 3, 4, 5, 6, 7}, nil, []byte{6}, current6, true, true},
		{[]byte{1, 2, 3, 4, 5, 6, 8}, nil, []byte{6}, current6, true, false},
		{[]byte{1, 2, 3, 4, 5, 6, 7, 8}, nil, []byte{8}, current7.child(7).mapping, true, false},
		{[]byte{1, 2, 3, 4, 5, 6, 7, 8, 9}, nil, []byte{8}, current7.child(7).mapping, true, false},
		{[]byte{1, 2, 3, 4, 5, 6, 7, 9, 9}, nil, []byte{9}, current7.child(7).mapping, true, false},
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
			if len(tt.key) == 0 {
				return
			}
			c := cursor[[]byte]{mapping: got}
			c.feed(tt.key)
			if c.found != tt.ok || !bytes.Equal(c.val, tt.val) || c.more() != tt.more {
				t.Errorf("cursor = %v, %v, more %v want %v, %v, more %v", c.val, c.found, c.more(), tt.val, tt.ok, tt.more)
			}
		})
	}
}
