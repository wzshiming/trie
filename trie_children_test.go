package trie

import (
	"math/rand"
	"testing"
)

func Test_children(t *testing.T) {
	order := rand.New(rand.NewSource(1)).Perm(256)
	nodes := make([]*node[int], 256)
	var ch children[node[int]]
	for i, c := range order {
		nodes[c] = &node[int]{data: c}
		ch.setChild(byte(c), nodes[c])
		if got := len(ch.nodes); got != i+1 {
			t.Fatalf("len(nodes) = %d want %d", got, i+1)
		}
		for _, d := range order[:i+1] {
			if got := ch.child(byte(d)); got != nodes[d] {
				t.Fatalf("after %d inserts child(%d) = %v want %v", i+1, d, got, nodes[d])
			}
		}
		for _, d := range order[i+1:] {
			if got := ch.child(byte(d)); got != nil {
				t.Fatalf("after %d inserts child(%d) = %v want nil", i+1, d, got)
			}
		}
	}
	next := 0
	all := ch.each(func(c byte, n *node[int]) bool {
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
	all = ch.each(func(c byte, n *node[int]) bool {
		visited++
		return c != 100
	})
	if visited != 101 || all {
		t.Errorf("each() stopping at 100 visited %d children and returned %v want 101, false", visited, all)
	}
	replaced := &node[int]{data: -1}
	ch.setChild(200, replaced)
	if got := ch.child(200); got != replaced || len(ch.nodes) != 256 {
		t.Errorf("replace: child(200) = %v, len = %d want %v, 256", got, len(ch.nodes), replaced)
	}
}
