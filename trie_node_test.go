package trie

import (
	"bytes"
	mrand "math/rand"
	"reflect"
	"sort"
	"strings"
	"testing"
	"unsafe"
)

// hasPointers reports whether a value of type t holds a pointer the garbage
// collector would follow.
func hasPointers(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Ptr, reflect.UnsafePointer, reflect.Map, reflect.Chan, reflect.Func,
		reflect.Interface, reflect.Slice, reflect.String:
		return true
	case reflect.Array:
		return t.Len() != 0 && hasPointers(t.Elem())
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			if hasPointers(t.Field(i).Type) {
				return true
			}
		}
	}
	return false
}

func Test_nodeLayout(t *testing.T) {
	for _, typ := range []reflect.Type{
		reflect.TypeOf(node[int]{}),
		reflect.TypeOf(node[struct{}]{}),
		reflect.TypeOf(node[[4]uint64]{}),
		// The children in a store hold no pointer whatever the nodes hold.
		reflect.TypeOf(children[node[*int]]{}),
	} {
		if hasPointers(typ) {
			t.Errorf("%v holds a pointer", typ)
		}
	}
	if !hasPointers(reflect.TypeOf(node[*int]{})) {
		t.Errorf("node[*int] holds no pointer")
	}

	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("the sizes below are those of 64-bit platforms")
	}
	sizes := []struct {
		name      string
		got, want uintptr
	}{
		{"node[int]", unsafe.Sizeof(node[int]{}), 24},
		{"node[bool]", unsafe.Sizeof(node[bool]{}), 16},
		{"node[struct{}]", unsafe.Sizeof(node[struct{}]{}), 16},
		{"node[string]", unsafe.Sizeof(node[string]{}), 32},
		{"children[node[int]]", unsafe.Sizeof(children[node[int]]{}), 40},
	}
	for _, s := range sizes {
		if s.got != s.want {
			t.Errorf("unsafe.Sizeof(%s) = %d want %d", s.name, s.got, s.want)
		}
	}
}

func Test_mapping_split(t *testing.T) {
	got := rootMapping[[]byte]()
	got.put([]byte{0, 1, 2, 3, 4, 5}, []byte{1})
	got.split(0, 3)
	want1 := mappingOf(
		at(0, &tnode[[]byte]{zip: []byte{1, 2, 3}, mapping: mappingOf(
			at(4, &tnode[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
		)}),
	)
	if !reflect.DeepEqual(shapeOf(got), want1) {
		t.Errorf("split() = %s, want %s", shapeOf(got), want1)
	}

	got.split(0, 2)
	want2 := mappingOf(
		at(0, &tnode[[]byte]{zip: []byte{1, 2}, mapping: mappingOf(
			at(3, &tnode[[]byte]{mapping: mappingOf(
				at(4, &tnode[[]byte]{zip: []byte{5}, data: []byte{1}, has: true}),
			)}),
		)}),
	)
	if !reflect.DeepEqual(shapeOf(got), want2) {
		t.Errorf("split() = %s, want %s", shapeOf(got), want2)
	}

	got.split(0, 2)
	if !reflect.DeepEqual(shapeOf(got), want2) {
		t.Errorf("split() at the whole zip = %s, want %s", shapeOf(got), want2)
	}
}

func Test_suffixMapping_split(t *testing.T) {
	got := rootSuffixMapping[[]byte]()
	got.put([]byte{1, 2, 3, 4, 5, 0}, []byte{1})
	got.split(0, 3)
	want1 := mappingOf(
		at(0, &tnode[[]byte]{zip: []byte{3, 4, 5}, mapping: mappingOf(
			at(2, &tnode[[]byte]{zip: []byte{1}, data: []byte{1}, has: true}),
		)}),
	)
	if !reflect.DeepEqual(suffixShapeOf(got), want1) {
		t.Errorf("split() = %s, want %s", suffixShapeOf(got), want1)
	}

	got.split(0, 2)
	want2 := mappingOf(
		at(0, &tnode[[]byte]{zip: []byte{4, 5}, mapping: mappingOf(
			at(3, &tnode[[]byte]{mapping: mappingOf(
				at(2, &tnode[[]byte]{zip: []byte{1}, data: []byte{1}, has: true}),
			)}),
		)}),
	)
	if !reflect.DeepEqual(suffixShapeOf(got), want2) {
		t.Errorf("split() = %s, want %s", suffixShapeOf(got), want2)
	}

	got.split(0, 2)
	if !reflect.DeepEqual(suffixShapeOf(got), want2) {
		t.Errorf("split() at the whole zip = %s, want %s", suffixShapeOf(got), want2)
	}
}

func Test_mapping_putChain(t *testing.T) {
	key := bytes.Repeat([]byte{'a'}, maxZip+4)
	key[maxZip+1] = 'b'
	got := rootMapping[int]()
	got.put(key, 1)
	want := mappingOf(
		at('a', &tnode[int]{zip: key[1 : maxZip+1], mapping: mappingOf(
			at('b', &tnode[int]{zip: []byte("aa"), data: 1, has: true}),
		)}),
	)
	if !reflect.DeepEqual(shapeOf(got), want) {
		t.Errorf("put() of %d bytes = %s, want %s", len(key), shapeOf(got), want)
	}

	suffix := rootSuffixMapping[int]()
	suffix.put(reversed(key), 1)
	if !mirrored(want, suffixShapeOf(suffix)) {
		t.Errorf("put() of %d bytes = %s, want the mirror image of %s", len(key), suffixShapeOf(suffix), want)
	}
}

// longKeys returns keys longer than a node can compress: one, and keys that
// end or leave it on each side of where it goes on to another node.
func longKeys() [][]byte {
	r := mrand.New(mrand.NewSource(1))
	long := make([]byte, 3*maxZip+5)
	for i := range long {
		long[i] = "ab"[r.Intn(2)]
	}
	keys := [][]byte{long}
	for _, n := range []int{1, maxZip, maxZip + 1, maxZip + 2, maxZip + 3, 2*maxZip + 2, 2*maxZip + 3, len(long) - 1} {
		keys = append(keys, long[:n], append(append([]byte(nil), long[:n]...), 'c', 'd'))
	}
	return keys
}

func TestTrie_LongKeys(t *testing.T) {
	keys := longKeys()
	for _, order := range []string{"long first", "long last"} {
		if order == "long last" {
			keys = append(keys[1:], keys[0])
		}
		mt := NewTrie[int]()
		ref := map[string]int{}
		depth := 0
		for i, k := range keys {
			mt.Put(k, i)
			ref[string(k)] = i
			if len(k) > depth {
				depth = len(k)
			}
		}
		if mt.Size() != len(ref) || mt.Depth() != depth {
			t.Errorf("%s: Size(), Depth() = %d, %d want %d, %d", order, mt.Size(), mt.Depth(), len(ref), depth)
		}

		var want []string
		for k := range ref {
			want = append(want, k)
		}
		sort.Strings(want)
		var got []string
		mt.All()(func(k []byte, v int) bool {
			got = append(got, string(k))
			if v != ref[string(k)] {
				t.Errorf("%s: All() key of %d bytes = %d want %d", order, len(k), v, ref[string(k)])
			}
			return true
		})
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: All() returned %d keys, want the %d stored", order, len(got), len(want))
		}

		for _, k := range keys {
			for _, q := range [][]byte{k, k[:len(k)-1], append(append([]byte(nil), k...), 'x')} {
				wantVal, wantOK := refLongest(ref, q)
				wantN := 0
				if wantOK {
					wantN = len(keys[wantVal])
				}
				if val, n, ok := mt.Get(q); val != wantVal || n != wantN || ok != wantOK {
					t.Errorf("%s: Get() of %d bytes = %d, %d, %v want %d, %d, %v", order, len(q), val, n, ok, wantVal, wantN, wantOK)
				}
				val, prefix, err := mt.MatchWithReader(strings.NewReader(string(q)))
				if wantOK && (val != wantVal || !bytes.HasPrefix(q, prefix) || len(prefix) < len(keys[wantVal])) {
					t.Errorf("%s: MatchWithReader() of %d bytes = %d, %d bytes, %v want %d", order, len(q), val, len(prefix), err, wantVal)
				}
			}
		}
	}
}

func TestSuffixTrie_LongKeys(t *testing.T) {
	keys := longKeys()
	for i, k := range keys {
		keys[i] = reversed(k)
	}
	mt := NewSuffixTrie[int]()
	mirror := NewTrie[int]()
	ref := map[string]int{}
	for i, k := range keys {
		mt.Put(k, i)
		mirror.Put(reversed(k), i)
		ref[string(k)] = i
	}
	if !mirrored(shapeOf(mirror.mapping()), suffixShapeOf(mt.mapping())) {
		t.Fatalf("mapping is not the mirror image of that of the trie of the reversed keys")
	}
	got, _ := suffixAll(mt)
	if len(got) != len(ref) {
		t.Errorf("All() returned %d keys, want the %d stored", len(got), len(ref))
	}
	for _, k := range got {
		if _, ok := ref[k]; !ok {
			t.Errorf("All() returned a key of %d bytes that was not stored", len(k))
		}
	}
	for _, k := range keys {
		for _, q := range [][]byte{k, k[1:], append([]byte{'x'}, k...)} {
			wantVal, wantOK := refLongestSuffix(ref, q)
			wantN := 0
			if wantOK {
				wantN = len(keys[wantVal])
			}
			if val, n, ok := mt.Get(q); val != wantVal || n != wantN || ok != wantOK {
				t.Errorf("Get() of %d bytes = %d, %d, %v want %d, %d, %v", len(q), val, n, ok, wantVal, wantN, wantOK)
			}
		}
	}
}
