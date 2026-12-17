package trie

import (
	"reflect"
	"testing"
)

func Test_node_split(t *testing.T) {
	var mappings arena[Mapping[[]byte]]
	got := &node[[]byte]{
		zip:  []byte{1, 2, 3, 4, 5},
		data: []byte{1},
		has:  true,
	}
	got.split(3, &mappings)
	want1 := &node[[]byte]{
		zip:  []byte{1, 2, 3},
		data: nil,
		mapping: mappingOf(
			at(4, &node[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
		),
	}
	if !reflect.DeepEqual(got, want1) {
		t.Errorf("put() = %s, want %s", got, want1)
	}

	got.split(2, &mappings)
	want2 := &node[[]byte]{
		zip:  []byte{1, 2},
		data: nil,
		mapping: mappingOf(
			at(3, &node[[]byte]{zip: nil, data: nil, mapping: mappingOf(
				at(4, &node[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
			)}),
		),
	}
	if !reflect.DeepEqual(got, want2) {
		t.Errorf("put() = %s, want %s", got, want2)
	}
}

func Test_node_String(t *testing.T) {
	want := &node[[]byte]{
		zip:  []byte{1, 2, 3, 4, 5},
		data: []byte{1},
	}
	t.Log(want.String())
}
