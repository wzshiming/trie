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

func TestTrie_WithPrefixAndPrefixesRange(t *testing.T) {
	mt := NewTrie[int]()
	for i, k := range []string{"b", "ab", "a", "abc", "abd"} {
		mt.Put([]byte(k), i)
	}
	var seq iter.Seq2[[]byte, int] = mt.WithPrefix([]byte("ab"))
	var got []string
	for k, v := range seq {
		got = append(got, string(k))
		if v == 3 {
			break
		}
	}
	if want := []string{"ab", "abc"}; !reflect.DeepEqual(got, want) {
		t.Errorf("range WithPrefix() with break = %q want %q", got, want)
	}

	seq, got = mt.Prefixes([]byte("abcd")), nil
	for k, v := range seq {
		got = append(got, string(k))
		if v == 1 {
			break
		}
	}
	if want := []string{"a", "ab"}; !reflect.DeepEqual(got, want) {
		t.Errorf("range Prefixes() with break = %q want %q", got, want)
	}
}

func TestSuffixTrie_WithSuffixAndSuffixesRange(t *testing.T) {
	mt := NewSuffixTrie[int]()
	for i, k := range []string{"b", "ba", "a", "cba", "dba"} {
		mt.Put([]byte(k), i)
	}
	var seq iter.Seq2[[]byte, int] = mt.WithSuffix([]byte("ba"))
	var got []string
	for k, v := range seq {
		got = append(got, string(k))
		if v == 3 {
			break
		}
	}
	if want := []string{"ba", "cba"}; !reflect.DeepEqual(got, want) {
		t.Errorf("range WithSuffix() with break = %q want %q", got, want)
	}

	seq, got = mt.Suffixes([]byte("dcba")), nil
	for k, v := range seq {
		got = append(got, string(k))
		if v == 1 {
			break
		}
	}
	if want := []string{"a", "ba"}; !reflect.DeepEqual(got, want) {
		t.Errorf("range Suffixes() with break = %q want %q", got, want)
	}
}
