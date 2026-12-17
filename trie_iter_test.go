//go:build go1.23

package trie

import (
	"iter"
	"reflect"
	"testing"
)

func TestTrie_AllRange(t *testing.T) {
	mt := NewTrie[int]()
	for i, k := range []string{"b", "ab", "a", "abc"} {
		mt.Put([]byte(k), i)
	}
	var seq iter.Seq2[[]byte, int] = mt.All()
	var got []string
	for k, v := range seq {
		got = append(got, string(k))
		if v == 1 {
			break
		}
	}
	if want := []string{"a", "ab"}; !reflect.DeepEqual(got, want) {
		t.Errorf("range All() with break = %q want %q", got, want)
	}
}

func TestSuffixTrie_AllRange(t *testing.T) {
	mt := NewSuffixTrie[int]()
	for i, k := range []string{"b", "ba", "a", "cba"} {
		mt.Put([]byte(k), i)
	}
	var seq iter.Seq2[[]byte, int] = mt.All()
	var got []string
	for k, v := range seq {
		got = append(got, string(k))
		if v == 1 {
			break
		}
	}
	if want := []string{"a", "ba"}; !reflect.DeepEqual(got, want) {
		t.Errorf("range All() with break = %q want %q", got, want)
	}
}
