package trie

import (
	"bytes"
	"fmt"
	mrand "math/rand"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func ExampleTrie_Delete() {
	mt := NewTrie[string]()
	mt.Put([]byte("/api/"), "api")
	mt.Put([]byte("/api/v1/"), "v1")

	val, ok := mt.Delete([]byte("/api/v1/"))
	fmt.Printf("%q %v\n", val, ok)
	// The key is gone: what it matched goes to the prefix above it.
	val, n, ok := mt.Get([]byte("/api/v1/users"))
	fmt.Printf("%q %d %v\n", val, n, ok)
	// A key that is not in the trie is not deleted.
	val, ok = mt.Delete([]byte("/api/v1/"))
	fmt.Printf("%q %v\n", val, ok)
	// Output:
	// "v1" true
	// "api" 5 true
	// "" false
}

func ExampleSuffixTrie_Delete() {
	mt := NewSuffixTrie[string]()
	mt.Put([]byte(".com"), "com")
	mt.Put([]byte(".example.com"), "example")

	val, ok := mt.Delete([]byte(".example.com"))
	fmt.Printf("%q %v\n", val, ok)
	val, n, ok := mt.Get([]byte("www.example.com"))
	fmt.Printf("%q %d %v\n", val, n, ok)
	// Output:
	// "example" true
	// "com" 4 true
}

// checkNodes is checkStore for the store of a trie, and checks what Delete
// has to keep of it as well: that every mapping is either one that the root
// leads to, by one way, and holds a child, or one that was released, which
// is zero; that every node has a value or children; that no two nodes
// compress the same bytes; and that the store counts as dead just the bytes
// that none does.
func checkNodes[T any](t *testing.T, s *store[node[T]]) {
	t.Helper()
	checkStore(t, s)
	// zips are the bytes that each node compresses: from where, to where.
	var zips [][2]uint64
	live := uint64(0)
	seen := map[uint32]bool{}
	var walk func(ch *children[node[T]])
	walk = func(ch *children[node[T]]) {
		if ch.len == 0 {
			// An empty trie has no nodes.
			return
		}
		run := s.nodes.run(ch.nodes, int(ch.len))
		for i := range run {
			n := &run[i]
			if !n.has && n.mapping == 0 {
				t.Errorf("a node has neither a value nor children")
			}
			to := n.zip + uint64(n.zipLen)
			if to > uint64(len(s.bytes)) {
				t.Errorf("a node compresses the bytes from %d to %d of %d", n.zip, to, len(s.bytes))
			} else if n.zipLen != 0 {
				zips = append(zips, [2]uint64{n.zip, to})
			}
			live += uint64(n.zipLen)
			if n.mapping == 0 {
				continue
			}
			if seen[n.mapping] {
				t.Errorf("two nodes have the mapping %#x", n.mapping)
				continue
			}
			seen[n.mapping] = true
			below := s.mappings.at(n.mapping)
			if below.len == 0 {
				t.Errorf("the mapping %#x of a node is empty", n.mapping)
			}
			walk(below)
		}
	}
	walk(&s.root)
	sort.Slice(zips, func(i, j int) bool { return zips[i][0] < zips[j][0] })
	for i := 1; i < len(zips); i++ {
		if zips[i][0] < zips[i-1][1] {
			t.Errorf("two nodes compress the bytes from %d to %d", zips[i][0], zips[i-1][1])
			break
		}
	}
	if got := uint64(len(s.bytes)) - s.dead; got != live {
		t.Errorf("%d bytes, %d of them dead, leave %d want the %d that nodes compress", len(s.bytes), s.dead, got, live)
	}
	free := map[uint32]bool{}
	for _, i := range s.mappings.free {
		if free[i] || seen[i] {
			t.Errorf("the mapping %#x is free, and free again or in use", i)
		}
		free[i] = true
		if !reflect.ValueOf(*s.mappings.at(i)).IsZero() {
			t.Errorf("the free mapping %#x holds %+v", i, *s.mappings.at(i))
		}
	}
	if len(seen)+len(free) != int(s.mappings.len) || int(s.mappings.used()) != len(seen) {
		t.Errorf("%d mappings, %d of them used: %d are in use and %d free", s.mappings.len, s.mappings.used(), len(seen), len(free))
	}
}

// keyed is what a Trie and a SuffixTrie of ints have in common.
type keyed interface {
	Put(key []byte, val int) bool
	Delete(key []byte) (int, bool)
	Get(key []byte) (int, int, bool)
	All() func(yield func(k []byte, v int) bool)
	Compact()
	Size() int
	Depth() int
	String() string
}

// subject is a trie to test Delete on: a Trie, or a SuffixTrie that is
// given every key reversed. What holds of keys and their prefixes in the one
// holds in the other then, so the same tests do for both.
type subject struct {
	keyed
	suffix bool
	store  *store[node[int]]
	shape  func() *tmapping[int]
	// under is WithPrefix, and over is Prefixes, or what they are for a
	// SuffixTrie.
	under, over func(q []byte) func(yield func(k []byte, v int) bool)
}

func newSubject(suffix bool) *subject {
	if suffix {
		mt := NewSuffixTrie[int]()
		shape := func() *tmapping[int] { return suffixShapeOf(mt.mapping()) }
		return &subject{mt, true, &mt.store, shape, mt.WithSuffix, mt.Suffixes}
	}
	mt := NewTrie[int]()
	shape := func() *tmapping[int] { return shapeOf(mt.mapping()) }
	return &subject{mt, false, &mt.store, shape, mt.WithPrefix, mt.Prefixes}
}

// key returns k as the trie is given it, or as the test is, of the other.
func (s *subject) key(k []byte) []byte {
	if s.suffix {
		return reversed(k)
	}
	return k
}

func (s *subject) put(k string, v int) bool      { return s.Put(s.key([]byte(k)), v) }
func (s *subject) del(k string) (int, bool)      { return s.Delete(s.key([]byte(k))) }
func (s *subject) get(k string) (int, int, bool) { return s.Get(s.key([]byte(k))) }

// yields returns the keys that seq yields, and their values.
func (s *subject) yields(seq func(yield func(k []byte, v int) bool)) (keys []string, vals []int) {
	seq(func(k []byte, v int) bool {
		keys, vals = append(keys, string(s.key(k))), append(vals, v)
		return true
	})
	return keys, vals
}

// rebuilt returns a trie as s is, that never held anything but ref.
func (s *subject) rebuilt(ref map[string]int) *subject {
	fresh := newSubject(s.suffix)
	for _, k := range sortedKeys(ref) {
		fresh.put(k, ref[k])
	}
	return fresh
}

// empty reports whether nothing is left of the trie.
func (s *subject) empty() bool {
	return reflect.DeepEqual(*s.store, store[node[int]]{}) && s.Size() == 0 && s.Depth() == 0
}

func sortedKeys(ref map[string]int) []string {
	var keys []string
	for k := range ref {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// refLongestKey returns the value and the length of the longest key in ref
// that is a prefix of q.
func refLongestKey(ref map[string]int, q []byte) (val, n int, ok bool) {
	for k, v := range ref {
		if len(k) > n && bytes.HasPrefix(q, []byte(k)) {
			val, n, ok = v, len(k), true
		}
	}
	return val, n, ok
}

// checkSubject checks that mt holds the entries of ref, in a store that is
// in order, and if canonical, that it is node for node what a trie is that
// never held any other key.
func checkSubject(t *testing.T, what string, mt *subject, ref map[string]int, canonical bool) {
	t.Helper()
	checkNodes(t, mt.store)
	want := sortedKeys(ref)
	depth := 0
	for _, k := range want {
		if len(k) > depth {
			depth = len(k)
		}
	}
	if mt.Size() != len(ref) || mt.Depth() < depth {
		t.Fatalf("%s: Size(), Depth() = %d, %d want %d, and %d or more", what, mt.Size(), mt.Depth(), len(ref), depth)
	}
	if canonical {
		if fresh := mt.rebuilt(ref); !reflect.DeepEqual(mt.shape(), fresh.shape()) {
			t.Fatalf("%s: the trie is %s want %s", what, mt, fresh)
		}
	}
	got, vals := mt.yields(mt.All())
	if !reflect.DeepEqual(got, want) {
		if canonical {
			t.Fatalf("%s: All() keys = %q want %q", what, got, want)
		}
		t.Fatalf("%s: All() returned %d keys, want the %d stored", what, len(got), len(want))
	}
	for i, k := range got {
		if vals[i] != ref[k] {
			t.Fatalf("%s: All() gave a key the value %d want %d", what, vals[i], ref[k])
		}
	}
}

// deleteTests are tries, and keys to delete from each one after another,
// with whether the key is there.
var deleteTests = []struct {
	name string
	keys []string
	del  []string
	want []bool
}{
	{"from an empty trie", nil, []string{"a"}, []bool{false}},
	{"the empty key", []string{"abc"}, []string{""}, []bool{false}},
	{"never put", []string{"abc"}, []string{"x", "b", "xbc"}, []bool{false, false, false}},
	{"ends in a zip", []string{"abc"}, []string{"a", "ab"}, []bool{false, false}},
	{"leaves a zip", []string{"abc"}, []string{"axc", "abx", "ax"}, []bool{false, false, false}},
	{"goes on after a leaf", []string{"abc"}, []string{"abcd"}, []bool{false}},
	{"goes on to no child", []string{"ab", "abc"}, []string{"abx", "abxy"}, []bool{false, false}},
	{"goes on, and leaves a zip", []string{"ab", "abcd"}, []string{"abcx", "abc"}, []bool{false, false}},
	{"a node that only branches", []string{"abc", "abd"}, []string{"ab", "a"}, []bool{false, false}},
	{"twice", []string{"abc", "abd"}, []string{"abc", "abc"}, []bool{true, false}},
	{"the only key", []string{"abc"}, []string{"abc"}, []bool{true}},
	{"the only key, of one byte", []string{"a"}, []string{"a"}, []bool{true}},
	{"a leaf of the root", []string{"a", "b", "c"}, []string{"b"}, []bool{true}},
	{"the first leaf of the root", []string{"a", "b", "c"}, []string{"a"}, []bool{true}},
	{"the last leaf of the root", []string{"a", "b", "c"}, []string{"c"}, []bool{true}},
	{"the leaf under a key", []string{"a", "ab"}, []string{"ab"}, []bool{true}},
	{"the leaf under a key, with a zip", []string{"ab", "abcd"}, []string{"abcd"}, []bool{true}},
	{"a leaf with one sibling", []string{"abc", "abd"}, []string{"abc"}, []bool{true}},
	{"a leaf with one sibling, the other", []string{"abc", "abd"}, []string{"abd"}, []bool{true}},
	{"a leaf with one sibling, no zips", []string{"ab", "ac"}, []string{"ab"}, []bool{true}},
	{"a leaf with one sibling, long zips", []string{"abcdefgh", "abcdxyzw"}, []string{"abcdxyzw"}, []bool{true}},
	{"a leaf with two siblings", []string{"abc", "abd", "abe"}, []string{"abd"}, []bool{true}},
	{"a leaf with one sibling under a key", []string{"ab", "abc", "abd"}, []string{"abc"}, []bool{true}},
	{"a leaf whose sibling has children", []string{"abc", "abde", "abdf"}, []string{"abc"}, []bool{true}},
	{"a leaf whose sibling has a value and a child", []string{"abc", "abd", "abde"}, []string{"abc"}, []bool{true}},
	{"a key with one child", []string{"a", "abc"}, []string{"a"}, []bool{true}},
	{"a key with one child that has children", []string{"ab", "abcd", "abce"}, []string{"ab"}, []bool{true}},
	{"a key with two children", []string{"a", "ab", "ac"}, []string{"a"}, []bool{true}},
	{"a key with two children, then those", []string{"a", "ab", "ac"}, []string{"a", "ab", "ac"}, []bool{true, true, true}},
	{"a key, then the one above it", []string{"a", "ab", "abc"}, []string{"ab", "a", "abc"}, []bool{true, true, true}},
	{"nodes become one all the way up", []string{"abcd", "abce", "abx", "ay"}, []string{"abcd", "abx", "ay"}, []bool{true, true, true}},
	{"every byte value", []string{"\x00", "\xff", "\x00\xff", "\xff\x00", "\x7f\x80"}, []string{"\x00", "\xff\x00", "\x80", "\xff"}, []bool{true, true, false, true}},
	{"what was deleted is put again", []string{"abc", "abd"}, []string{"abc", "abd"}, []bool{true, true}},
}

func testDelete(t *testing.T, suffix bool) {
	for _, tt := range deleteTests {
		mt := newSubject(suffix)
		ref := map[string]int{}
		for i, k := range tt.keys {
			mt.put(k, i+1)
			ref[k] = i + 1
		}
		for i, k := range tt.del {
			what := fmt.Sprintf("%s: Delete(%q)", tt.name, k)
			before := mt.String()
			val, ok := mt.del(k)
			if wantVal := ref[k]; val != wantVal || ok != tt.want[i] {
				t.Errorf("%s = %d, %v want %d, %v", what, val, ok, wantVal, tt.want[i])
			}
			if after := mt.String(); !tt.want[i] && after != before {
				t.Errorf("%s of a key that is not there left %s of %s", what, after, before)
			}
			delete(ref, k)
			checkSubject(t, what, mt, ref, true)
		}
		// The trie takes the keys again as one that never held them.
		for i, k := range tt.del {
			if k == "" {
				continue
			}
			mt.put(k, -i)
			ref[k] = -i
			checkSubject(t, fmt.Sprintf("%s: Put(%q) again", tt.name, k), mt, ref, true)
		}
		// And nothing is left of it once all are deleted.
		for _, k := range sortedKeys(ref) {
			if val, ok := mt.del(k); val != ref[k] || !ok {
				t.Errorf("%s: Delete(%q) of all = %d, %v want %d, true", tt.name, k, val, ok, ref[k])
			}
		}
		if !mt.empty() {
			t.Errorf("%s: with every key deleted, the trie is %s in %+v, with Size() = %d, Depth() = %d",
				tt.name, mt, *mt.store, mt.Size(), mt.Depth())
		}
	}
}

func TestTrie_Delete(t *testing.T)       { testDelete(t, false) }
func TestSuffixTrie_Delete(t *testing.T) { testDelete(t, true) }

// testDeleteRandom puts and deletes random keys, and checks the trie against
// a map, and against a trie that never held any other key.
func testDeleteRandom(t *testing.T, suffix bool) {
	for seed := int64(0); seed < 20; seed++ {
		r := mrand.New(mrand.NewSource(seed))
		pool, _ := randomEntries(r, 300)
		mt := newSubject(suffix)
		ref := map[string]int{}
		for step := 0; step < 4000; step++ {
			what := fmt.Sprintf("seed %d, step %d", seed, step)
			k := pool[r.Intn(len(pool))]
			if r.Intn(8) == 0 {
				// A key that may well not be in the trie, though part of it is.
				switch r.Intn(3) {
				case 0:
					k = k[:1+r.Intn(len(k))]
				case 1:
					k = append(append([]byte(nil), k...), randomKey(r, 4)...)
				default:
					k = randomKey(r, 10)
				}
			}
			// The keys come and go in waves, so that the trie is small and
			// large by turns.
			if r.Intn(100) < 10+75*(step/500%2) {
				mt.put(string(k), step)
				ref[string(k)] = step
			} else {
				val, ok := mt.del(string(k))
				if wantVal, wantOK := ref[string(k)]; val != wantVal || ok != wantOK {
					t.Fatalf("%s: Delete(%q) = %d, %v want %d, %v", what, k, val, ok, wantVal, wantOK)
				}
				delete(ref, string(k))
			}
			if step == 2100 {
				// Half way, at its largest, it loses every key.
				for _, k := range shuffledKeys(pool) {
					val, ok := mt.del(string(k))
					if wantVal, wantOK := ref[string(k)]; val != wantVal || ok != wantOK {
						t.Fatalf("%s: Delete(%q) of all = %d, %v want %d, %v", what, k, val, ok, wantVal, wantOK)
					}
					delete(ref, string(k))
					checkNodes(t, mt.store)
				}
				for _, k := range sortedKeys(ref) {
					mt.del(k)
					delete(ref, k)
				}
				if !mt.empty() {
					t.Fatalf("%s: with every key deleted, the trie is %s in %+v", what, mt, *mt.store)
				}
			}
			if seed%2 == 1 && step%5 == 0 {
				// Every other trie has to move its nodes for each block it allocates.
				tighten(mt.store)
			}
			if seed%4 >= 2 && step%97 == 13 {
				// And half of them are compacted now and then.
				mt.Compact()
				checkCompact(t, mt.store)
				depth := 0
				for k := range ref {
					if len(k) > depth {
						depth = len(k)
					}
				}
				if mt.Depth() != depth {
					t.Fatalf("%s: Compact() left Depth() = %d want %d", what, mt.Depth(), depth)
				}
			}
			if step%40 != 0 && len(ref) != 0 {
				continue
			}

			checkSubject(t, what, mt, ref, true)
			want := sortedKeys(ref)
			for _, q := range randomQueries(r, pool[:8]) {
				val, n, ok := mt.get(string(q))
				if wantVal, wantN, wantOK := refLongestKey(ref, q); val != wantVal || n != wantN || ok != wantOK {
					t.Fatalf("%s: Get(%q) = %d, %d, %v want %d, %d, %v", what, q, val, n, ok, wantVal, wantN, wantOK)
				}
				// The keys that q is a prefix of, and those that are prefixes of q.
				var under, over []string
				for _, k := range want {
					if bytes.HasPrefix([]byte(k), q) {
						under = append(under, k)
					}
				}
				for n := 1; n <= len(q); n++ {
					if _, ok := ref[string(q[:n])]; ok {
						over = append(over, string(q[:n]))
					}
				}
				for i, wantKeys := range [][]string{under, over} {
					seq := mt.under(mt.key(q))
					if i == 1 {
						seq = mt.over(mt.key(q))
					}
					got, vals := mt.yields(seq)
					if !reflect.DeepEqual(got, wantKeys) {
						t.Fatalf("%s: the keys under and over %q: %d yields %q want %q", what, q, i, got, wantKeys)
					}
					for j, k := range got {
						if vals[j] != ref[k] {
							t.Fatalf("%s: the keys under and over %q: %d yields %q = %d want %d", what, q, i, k, vals[j], ref[k])
						}
					}
				}
			}
		}
	}
}

func TestTrie_DeleteRandomAgainstReference(t *testing.T)       { testDeleteRandom(t, false) }
func TestSuffixTrie_DeleteRandomAgainstReference(t *testing.T) { testDeleteRandom(t, true) }

// TestSuffixTrie_DeleteMirror checks that Delete leaves a suffix trie node
// for node the mirror image of the trie of the reversed keys, as Put does.
func TestSuffixTrie_DeleteMirror(t *testing.T) {
	r := mrand.New(mrand.NewSource(1))
	pool, _ := randomEntries(r, 300)
	mt := NewSuffixTrie[int]()
	mirror := NewTrie[int]()
	for step := 0; step < 3000; step++ {
		k := pool[r.Intn(len(pool))]
		if r.Intn(100) < 10+75*(step/500%2) {
			mt.Put(k, step)
			mirror.Put(reversed(k), step)
		} else {
			val, ok := mt.Delete(k)
			if wantVal, wantOK := mirror.Delete(reversed(k)); val != wantVal || ok != wantOK {
				t.Fatalf("step %d: Delete(%q) = %d, %v want %d, %v", step, k, val, ok, wantVal, wantOK)
			}
		}
		if !mirrored(shapeOf(mirror.mapping()), suffixShapeOf(mt.mapping())) {
			t.Fatalf("step %d: mapping = %s want the mirror image of %s", step, mt, mirror)
		}
		if mt.Size() != mirror.Size() || mt.Depth() != mirror.Depth() {
			t.Fatalf("step %d: Size(), Depth() = %d, %d want %d, %d", step, mt.Size(), mt.Depth(), mirror.Size(), mirror.Depth())
		}
	}
}

// testDeleteLongKeys deletes keys longer than a node can compress, and keys
// that end or leave such a key where it goes on from one node to another.
func testDeleteLongKeys(t *testing.T, suffix bool) {
	keys := longKeys()
	for _, order := range []string{"as put", "last put first", "shuffled"} {
		mt := newSubject(suffix)
		ref := map[string]int{}
		for i, k := range keys {
			mt.put(string(k), i)
			ref[string(k)] = i
		}
		del := shuffledKeys(keys)
		switch order {
		case "as put":
			del = keys
		case "last put first":
			for i, k := range keys {
				del[len(del)-1-i] = k
			}
		}
		for i, k := range del {
			what := fmt.Sprintf("%s: delete %d", order, i)
			if val, ok := mt.del(string(k)); val != ref[string(k)] || !ok {
				t.Fatalf("%s = %d, %v want %d, true", what, val, ok, ref[string(k)])
			}
			delete(ref, string(k))
			checkSubject(t, what, mt, ref, false)
			// Each of them, deleted or not, finds the longest that is left.
			for j, q := range keys {
				val, n, ok := mt.get(string(q))
				if wantVal, wantN, wantOK := refLongestKey(ref, q); val != wantVal || n != wantN || ok != wantOK {
					t.Fatalf("%s: Get() of key %d = %d, %d, %v want %d, %d, %v", what, j, val, n, ok, wantVal, wantN, wantOK)
				}
			}
			if val, ok := mt.del(string(k)); val != 0 || ok {
				t.Fatalf("%s, again = %d, %v want 0, false", what, val, ok)
			}
		}
		if !mt.empty() {
			t.Errorf("%s: with every key deleted, the store is %+v, with Size() = %d, Depth() = %d",
				order, *mt.store, mt.Size(), mt.Depth())
		}
	}
}

func TestTrie_DeleteLongKeys(t *testing.T)       { testDeleteLongKeys(t, false) }
func TestSuffixTrie_DeleteLongKeys(t *testing.T) { testDeleteLongKeys(t, true) }

// testDeleteChain deletes from tries with a key that takes a chain of nodes:
// the chain goes with its key, and nodes become one only when a node can
// compress the bytes of both.
func testDeleteChain(t *testing.T, suffix bool) {
	a := func(n int) string { return strings.Repeat("a", n) }
	chain := a(3 * maxZip)
	tests := []struct {
		name string
		keys []string
		del  []string
		// mappings is how many the trie has after the keys are put, and
		// after each is deleted.
		mappings []uint32
	}{
		{"a chain alone", []string{chain}, []string{chain}, []uint32{2, 0}},
		{"a chain next to a key", []string{chain, "b"}, []string{chain}, []uint32{2, 0}},
		{"a chain under a key", []string{a(10), chain}, []string{chain}, []uint32{3, 0}},
		{"a chain that a key leaves", []string{chain, a(maxZip+101) + "x"}, []string{chain}, []uint32{3, 1}},
		{"a key that leaves a chain", []string{chain, a(maxZip+101) + "x"}, []string{a(maxZip+101) + "x"}, []uint32{3, 2}},
		// The node and its child compress as much as one node can.
		{"become one node that is full", []string{"c" + a(100) + "y" + a(maxZip-101), "c" + a(100) + "z"},
			[]string{"c" + a(100) + "z"}, []uint32{1, 0}},
		// And a byte more: they stay two.
		{"stay two nodes", []string{"c" + a(maxZip) + "y", "c" + a(maxZip) + "z"},
			[]string{"c" + a(maxZip) + "z"}, []uint32{1, 1}},
		{"stay two nodes, the second with a zip", []string{"c" + a(maxZip) + "y" + a(200), "c" + a(maxZip) + "z" + a(300)},
			[]string{"c" + a(maxZip) + "z" + a(300)}, []uint32{1, 1}},
	}
	for _, tt := range tests {
		mt := newSubject(suffix)
		ref := map[string]int{}
		for i, k := range tt.keys {
			mt.put(k, i+1)
			ref[k] = i + 1
		}
		for i, k := range append([]string{""}, tt.del...) {
			what := fmt.Sprintf("%s: delete %d", tt.name, i)
			if i != 0 {
				if val, ok := mt.del(k); val != ref[k] || !ok {
					t.Errorf("%s = %d, %v want %d, true", what, val, ok, ref[k])
				}
				delete(ref, k)
			}
			if got := mt.store.mappings.used(); got != tt.mappings[i] {
				t.Errorf("%s: the trie has %d mappings want %d", what, got, tt.mappings[i])
			}
			checkSubject(t, what, mt, ref, false)
			// These are all as a trie is that never held the other keys.
			if fresh := mt.rebuilt(ref); !reflect.DeepEqual(mt.shape(), fresh.shape()) {
				t.Errorf("%s: the trie is not as one that never held the key", what)
			}
			for _, q := range tt.keys {
				val, n, ok := mt.get(q)
				if wantVal, wantN, wantOK := refLongestKey(ref, []byte(q)); val != wantVal || n != wantN || ok != wantOK {
					t.Errorf("%s: Get() = %d, %d, %v want %d, %d, %v", what, val, n, ok, wantVal, wantN, wantOK)
				}
			}
		}
	}

	// A node and its only child that compress more than one node can are
	// not what Put makes of the key, once the child became one with a child
	// of its own. They stay as they are.
	long := "c" + a(100) + "y" + a(maxZip-101) + "p" + a(50)
	side, end := "c"+a(100)+"z", "c"+a(100)+"y"+a(maxZip-101)+"q"
	mt := newSubject(suffix)
	ref := map[string]int{long: 1}
	mt.put(long, 1)
	mt.put(side, 2)
	mt.put(end, 3)
	mt.del(end)
	mt.del(side)
	checkSubject(t, "two nodes too long for one", mt, ref, false)
	root := mt.store.nodes.elem(mt.store.root.nodes, 0)
	if mt.store.root.len != 1 || root.zipLen != 100 || root.has || mt.store.mappings.used() != 1 {
		t.Fatalf("two nodes too long for one: the root has %d children, the first compresses %d bytes; %d mappings",
			mt.store.root.len, root.zipLen, mt.store.mappings.used())
	}
	below := mt.store.mappings.at(root.mapping)
	if child := mt.store.nodes.elem(below.nodes, 0); below.len != 1 || child.zipLen != maxZip-50 || !child.has || child.mapping != 0 {
		t.Errorf("two nodes too long for one: the second of %d compresses %d bytes", below.len, child.zipLen)
	}
	for _, q := range []string{long, long + "x", long[:len(long)-1], side, end} {
		val, n, ok := mt.get(q)
		if wantVal, wantN, wantOK := refLongestKey(ref, []byte(q)); val != wantVal || n != wantN || ok != wantOK {
			t.Errorf("two nodes too long for one: Get() = %d, %d, %v want %d, %d, %v", val, n, ok, wantVal, wantN, wantOK)
		}
	}
	// A key put between them still splits the first.
	mt.put(side, 4)
	ref[side] = 4
	checkSubject(t, "two nodes too long for one: Put", mt, ref, false)
	if val, ok := mt.del(long); val != 1 || !ok {
		t.Errorf("two nodes too long for one: Delete() = %d, %v want 1, true", val, ok)
	}
	delete(ref, long)
	checkSubject(t, "two nodes too long for one: Delete", mt, ref, true)
	if val, ok := mt.del(side); val != 4 || !ok || !mt.empty() {
		t.Errorf("two nodes too long for one: Delete() of the last = %d, %v want 4, true, and nothing left", val, ok)
	}
}

func TestTrie_DeleteChain(t *testing.T)       { testDeleteChain(t, false) }
func TestSuffixTrie_DeleteChain(t *testing.T) { testDeleteChain(t, true) }

// holds reports whether a node of s holds val, be it in use or not.
func holds[T comparable](s *store[node[T]], val T) bool {
	for _, chunk := range s.nodes.chunks {
		for _, n := range chunk[:cap(chunk)] {
			if n.data == val {
				return true
			}
		}
	}
	return false
}

// Test_deleteDropsValue checks that no node keeps the value of a key that
// was deleted, which would keep what it points to from the garbage
// collector, and that the other keys keep theirs.
func Test_deleteDropsValue(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		del  string
	}{
		{"a key with children", []string{"a", "ab", "ac"}, "a"},
		{"a key with one child", []string{"a", "abc"}, "a"},
		{"the first leaf", []string{"ab", "ac", "ad"}, "ab"},
		{"the last leaf", []string{"ab", "ac", "ad"}, "ad"},
		{"the only leaf of a key", []string{"a", "ab"}, "ab"},
		{"a leaf with one sibling", []string{"abc", "abd"}, "abc"},
		{"a leaf with one sibling that has children", []string{"abc", "abde", "abdf"}, "abc"},
		{"a chain", []string{strings.Repeat("a", 2*maxZip+10), "b"}, strings.Repeat("a", 2*maxZip+10)},
	}
	for _, tt := range tests {
		for _, suffix := range []bool{false, true} {
			vals := map[string]*int{}
			for _, k := range tt.keys {
				vals[k] = new(int)
			}
			var s *store[node[*int]]
			var put func(k []byte, v *int) bool
			var del func(k []byte) (*int, bool)
			var get func(k []byte) (*int, int, bool)
			if suffix {
				mt := NewSuffixTrie[*int]()
				s, put, del, get = &mt.store, mt.Put, mt.Delete, mt.Get
			} else {
				mt := NewTrie[*int]()
				s, put, del, get = &mt.store, mt.Put, mt.Delete, mt.Get
			}
			for _, k := range tt.keys {
				put([]byte(k), vals[k])
			}
			if val, ok := del([]byte(tt.del)); val != vals[tt.del] || !ok {
				t.Errorf("%s, suffix %v: Delete() = %p, %v want %p, true", tt.name, suffix, val, ok, vals[tt.del])
			}
			if holds(s, vals[tt.del]) {
				t.Errorf("%s, suffix %v: a node holds the value of the deleted key", tt.name, suffix)
			}
			for _, k := range tt.keys {
				if k == tt.del {
					continue
				}
				if val, n, ok := get([]byte(k)); val != vals[k] || n != len(k) || !ok {
					t.Errorf("%s, suffix %v: Get(%q) = %p, %d, %v want %p, %d, true", tt.name, suffix, k, val, n, ok, vals[k], len(k))
				}
			}
			checkNodes(t, s)
		}
	}
}

// Test_sweep checks that sweep leaves the bytes alone while few are dead,
// and then rewrites them as just those the nodes compress, in the order of
// the keys.
func Test_sweep(t *testing.T) {
	for _, suffix := range []bool{false, true} {
		mt := newSubject(suffix)
		ref := map[string]int{}
		for i := 0; i < 100; i++ {
			k := fmt.Sprintf("%02d/a key with a long tail/%02d", i%10, i)
			mt.put(k, i)
			ref[k] = i
		}
		s := mt.store
		// Delete, but for the sweep at its end.
		del := func(k string) {
			var ok bool
			if suffix {
				_, ok = suffixMapping[int]{&s.root, s}.delete(reversed([]byte(k)))
			} else {
				_, ok = mapping[int]{&s.root, s}.delete([]byte(k))
			}
			if !ok {
				t.Fatalf("suffix %v: delete(%q) found no key", suffix, k)
			}
			delete(ref, k)
		}
		swept := 0
		for _, k := range sortedKeys(ref) {
			if len(ref) == 1 {
				break
			}
			del(k)
			before, dead := s.bytes, s.dead
			live := uint64(len(s.bytes)) - s.dead
			due := dead > live+uint64(s.nodes.held-s.nodes.idle)
			shape := mt.shape()
			sweep(s)
			if !reflect.DeepEqual(mt.shape(), shape) {
				t.Fatalf("suffix %v: sweep() changed the trie", suffix)
			}
			if !due {
				if len(s.bytes) != len(before) || &s.bytes[0] != &before[0] || s.dead != dead {
					t.Fatalf("suffix %v: sweep() rewrote %d bytes, %d of them dead", suffix, len(before), dead)
				}
				continue
			}
			swept++
			if s.dead != 0 || uint64(len(s.bytes)) != live || cap(s.bytes) != len(s.bytes) {
				t.Fatalf("suffix %v: sweep() left %d bytes with room for %d, %d of them dead, want %d",
					suffix, len(s.bytes), cap(s.bytes), s.dead, live)
			}
			// The zips are one after another as a walk comes to them.
			next := uint64(0)
			var walk func(ch *children[node[int]])
			walk = func(ch *children[node[int]]) {
				run := s.nodes.run(ch.nodes, int(ch.len))
				for i := range run {
					if run[i].zip != next {
						t.Fatalf("suffix %v: sweep() left a zip at %d want %d", suffix, run[i].zip, next)
					}
					next += uint64(run[i].zipLen)
					if run[i].mapping != 0 {
						walk(s.mappings.at(run[i].mapping))
					}
				}
			}
			walk(&s.root)
			checkNodes(t, s)
		}
		if swept == 0 || swept > 8 {
			t.Errorf("suffix %v: deleting 99 of 100 keys swept the bytes %d times, want a few", suffix, swept)
		}
	}
}

// testDeleteChurn checks that a trie whose keys come and go does not take
// more and more memory for it: the mappings and the blocks of nodes that
// are given up are used again, and the bytes are swept.
func testDeleteChurn(t *testing.T, suffix bool) {
	r := mrand.New(mrand.NewSource(1))
	keys := pathKeys(3000)
	mt := newSubject(suffix)
	s := mt.store
	in := make([]bool, len(keys))
	peak := uint32(0)
	warm := 0
	const rounds = 60
	for round := 0; round < rounds; round++ {
		// Each round deletes most of the keys that are in and puts most of
		// those that are not.
		for _, i := range r.Perm(len(keys)) {
			if r.Intn(10) == 0 {
				continue
			}
			if in[i] {
				if val, ok := mt.del(string(keys[i])); val != i || !ok {
					t.Fatalf("round %d: Delete(%q) = %d, %v want %d, true", round, keys[i], val, ok, i)
				}
				// The dead bytes are no more than sweep allows.
				if live := uint64(len(s.bytes)) - s.dead; s.dead > live+uint64(s.nodes.held-s.nodes.idle) {
					t.Fatalf("round %d: %d of %d bytes are dead, with %d nodes", round, s.dead, len(s.bytes), s.nodes.held-s.nodes.idle)
				}
			} else {
				mt.put(string(keys[i]), i)
			}
			in[i] = !in[i]
			if used := s.mappings.used(); used > peak {
				peak = used
			}
		}
		if round == rounds/6 {
			warm = room(s) + 4*cap(s.mappings.free)
		}
	}
	checkNodes(t, s)
	// No mapping is added while one that was released is free.
	if s.mappings.len != peak {
		t.Errorf("the trie has %d mappings, and never used more than %d at a time", s.mappings.len, peak)
	}
	// What the trie takes after many rounds is what it took after a few.
	if got := room(s) + 4*cap(s.mappings.free); got > warm+warm/4 {
		t.Errorf("after %d rounds the trie takes %d bytes, after %d it took %d", rounds, got, rounds/6, warm)
	}
	ref := map[string]int{}
	for i, k := range keys {
		if in[i] {
			ref[string(k)] = i
		}
	}
	checkSubject(t, "churn", mt, ref, true)
}

func TestTrie_DeleteChurn(t *testing.T)       { testDeleteChurn(t, false) }
func TestSuffixTrie_DeleteChurn(t *testing.T) { testDeleteChurn(t, true) }

// TestTrie_DeleteDepth checks what Depth is after a Delete: no less than the
// longest key, and just that once the trie is compacted.
func TestTrie_DeleteDepth(t *testing.T) {
	for _, suffix := range []bool{false, true} {
		mt := newSubject(suffix)
		mt.put("a", 1)
		mt.put("abcdef", 2)
		mt.put("xyz", 3)
		mt.del("abcdef")
		if mt.Depth() < 3 {
			t.Errorf("suffix %v: Depth() = %d want 3 or more", suffix, mt.Depth())
		}
		// The iterators have room for the keys whatever it is.
		if got, _ := mt.yields(mt.All()); !reflect.DeepEqual(got, []string{"a", "xyz"}) {
			t.Errorf("suffix %v: All() keys = %q want [a xyz]", suffix, got)
		}
		mt.Compact()
		if mt.Depth() != 3 {
			t.Errorf("suffix %v: Depth() = %d after Compact() want 3", suffix, mt.Depth())
		}
		mt.del("xyz")
		mt.Compact()
		if mt.Depth() != 1 {
			t.Errorf("suffix %v: Depth() = %d after Compact() want 1", suffix, mt.Depth())
		}
		if got, _ := mt.yields(mt.All()); !reflect.DeepEqual(got, []string{"a"}) {
			t.Errorf("suffix %v: All() keys = %q want [a]", suffix, got)
		}
	}
}

// BenchmarkTrie_DeleteLarge times deleting every key of a large trie, in the
// order they were put.
func BenchmarkTrie_DeleteLarge(b *testing.B) {
	keys := pathKeys(100000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		mt := pathTrie(keys)
		b.StartTimer()
		for _, k := range keys {
			mt.Delete(k)
		}
	}
}

// BenchmarkTrie_DeleteLargeShuffled is BenchmarkTrie_DeleteLarge with the
// keys in a random order.
func BenchmarkTrie_DeleteLargeShuffled(b *testing.B) {
	keys := pathKeys(100000)
	del := shuffledKeys(keys)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		mt := pathTrie(keys)
		b.StartTimer()
		for _, k := range del {
			mt.Delete(k)
		}
	}
}

// BenchmarkTrie_PutDeleteLarge times deleting a key of a large trie and
// putting it back, which leaves the trie as large as it was.
func BenchmarkTrie_PutDeleteLarge(b *testing.B) {
	keys := pathKeys(100000)
	mt := pathTrie(keys)
	keys = shuffledKeys(keys)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		k := keys[i%len(keys)]
		val, _ := mt.Delete(k)
		mt.Put(k, val)
	}
}

// BenchmarkSuffixTrie_DeleteLarge is BenchmarkTrie_DeleteLarge for a SuffixTrie.
func BenchmarkSuffixTrie_DeleteLarge(b *testing.B) {
	keys := pathKeys(100000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		mt := NewSuffixTrie[int]()
		for i, k := range keys {
			mt.Put(k, i)
		}
		b.StartTimer()
		for _, k := range keys {
			mt.Delete(k)
		}
	}
}
