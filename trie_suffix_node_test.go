package trie

import (
	"reflect"
	"testing"
)

func Test_suffixNode_split(t *testing.T) {
	var mappings arena[SuffixMapping[[]byte]]
	got := &suffixNode[[]byte]{
		zip:  []byte{1, 2, 3, 4, 5},
		data: []byte{1},
		has:  true,
	}
	got.split(3, &mappings)
	want1 := &suffixNode[[]byte]{
		zip:  []byte{3, 4, 5},
		data: nil,
		mapping: suffixMappingOf(
			suffixAt(2, &suffixNode[[]byte]{zip: []byte{1}, data: []byte{1}, has: true}),
		),
	}
	if !reflect.DeepEqual(got, want1) {
		t.Errorf("split() = %s, want %s", got, want1)
	}

	got.split(2, &mappings)
	want2 := &suffixNode[[]byte]{
		zip:  []byte{4, 5},
		data: nil,
		mapping: suffixMappingOf(
			suffixAt(3, &suffixNode[[]byte]{zip: nil, data: nil, mapping: suffixMappingOf(
				suffixAt(2, &suffixNode[[]byte]{zip: []byte{1}, data: []byte{1}, has: true}),
			)}),
		),
	}
	if !reflect.DeepEqual(got, want2) {
		t.Errorf("split() = %s, want %s", got, want2)
	}

	got.split(2, &mappings)
	if !reflect.DeepEqual(got, want2) {
		t.Errorf("split() at the whole zip = %s, want %s", got, want2)
	}
}

func Test_suffixNode_String(t *testing.T) {
	want := &suffixNode[[]byte]{
		zip:  []byte{1, 2, 3, 4, 5},
		data: []byte{1},
	}
	t.Log(want.String())
}
