package trie

import (
	"bytes"
	"crypto/rand"
	"fmt"
	mrand "math/rand"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func ExampleTrie_Get() {
	mt := NewTrie[string]()
	mt.Put([]byte("/api/"), "api")
	mt.Put([]byte("/api/v1/"), "v1")

	for _, path := range []string{"/api/v1/users", "/api/v2/users", "/static/app.js"} {
		val, n, ok := mt.Get([]byte(path))
		fmt.Printf("%s: %q %v, rest %q\n", path, val, ok, path[n:])
	}
	// Output:
	// /api/v1/users: "v1" true, rest "users"
	// /api/v2/users: "api" true, rest "v2/users"
	// /static/app.js: "" false, rest "/static/app.js"
}

func ExampleTrie_WithPrefix() {
	mt := NewTrie[string]()
	mt.Put([]byte("/api/v1/users"), "users")
	mt.Put([]byte("/api/v1/teams"), "teams")
	mt.Put([]byte("/api/v2/users"), "users v2")
	mt.Put([]byte("/static/"), "static")

	mt.WithPrefix([]byte("/api/v1/"))(func(k []byte, v string) bool {
		fmt.Printf("%s: %q\n", k, v)
		return true
	})
	// Output:
	// /api/v1/teams: "teams"
	// /api/v1/users: "users"
}

func ExampleTrie_Prefixes() {
	mt := NewTrie[string]()
	mt.Put([]byte("/"), "root")
	mt.Put([]byte("/api/"), "api")
	mt.Put([]byte("/api/v1/"), "v1")
	mt.Put([]byte("/api/v2/"), "v2")

	mt.Prefixes([]byte("/api/v1/users"))(func(k []byte, v string) bool {
		fmt.Printf("%s: %q\n", k, v)
		return true
	})
	// Output:
	// /: "root"
	// /api/: "api"
	// /api/v1/: "v1"
}

func TestTrie_GetEmptyAndZero(t *testing.T) {
	if val, n, ok := NewTrie[int]().Get([]byte("a")); val != 0 || n != 0 || ok {
		t.Errorf("Get() on an empty trie = %d, %d, %v want 0, 0, false", val, n, ok)
	}
	if val, n, ok := NewSuffixTrie[int]().Get([]byte("a")); val != 0 || n != 0 || ok {
		t.Errorf("Get() on an empty suffix trie = %d, %d, %v want 0, 0, false", val, n, ok)
	}

	// A stored zero value is told from no match by ok, not by val.
	mt := NewTrie[int]()
	mt.Put([]byte("ab"), 0)
	// The suffix trie holds the mirror image, so each lookup is mirrored too.
	st := NewSuffixTrie[int]()
	st.Put([]byte("ba"), 0)
	tests := []struct {
		key string
		n   int
		ok  bool
	}{
		{"", 0, false},
		{"a", 0, false},
		{"ab", 2, true},
		{"abc", 2, true},
	}
	for _, tt := range tests {
		if val, n, ok := mt.Get([]byte(tt.key)); val != 0 || n != tt.n || ok != tt.ok {
			t.Errorf("Get(%q) = %d, %d, %v want 0, %d, %v", tt.key, val, n, ok, tt.n, tt.ok)
		}
		rev := string(reversed([]byte(tt.key)))
		if val, n, ok := st.Get([]byte(rev)); val != 0 || n != tt.n || ok != tt.ok {
			t.Errorf("suffix Get(%q) = %d, %d, %v want 0, %d, %v", rev, val, n, ok, tt.n, tt.ok)
		}
	}
}

func BenchmarkTrie_Get1(b *testing.B) {
	mt := NewTrie[[]byte]()

	regs := []struct {
		key []byte
		val []byte
	}{
		{[]byte("GET /"), []byte("http")},
		{[]byte("DELETE /"), []byte("http")},
	}

	for _, reg := range regs {
		mt.Put(reg.key, reg.val)
	}

	d := []byte("DELETE /index")
	for i := 0; i != b.N; i++ {
		mt.Get(d)
	}
}

func BenchmarkTrie_Get2(b *testing.B) {
	mt := NewTrie[[]byte]()

	regs := []struct {
		key []byte
		val []byte
	}{
		{[]byte("PUT /"), []byte("http")},
		{[]byte("POST /"), []byte("http")},
	}

	for _, reg := range regs {
		mt.Put(reg.key, reg.val)
	}

	d := []byte("POST /index")
	for i := 0; i != b.N; i++ {
		mt.Get(d)
	}
}

func BenchmarkTrie_Put1(b *testing.B) {
	mt := NewTrie[[]byte]()
	data := []byte("http")
	var key [8]byte
	for i := 0; i != b.N; i++ {
		rand.Read(key[:])
		mt.Put(key[:], data)
	}
}

func TestTrie_GetAndPutAndAll(t *testing.T) {
	mt := NewTrie[[]byte]()

	regs := []string{
		"AAAAAAAAAA",
		"AB",
		"ABC",
		"ABCD",
		"BCDE",
		"BCD",
		"BC",

		"AA",
		"AABB",
		"AABBCC",
		"AABBCCDD",
		"BBCCDDEE",
		"BBCCDD",
		"BBCC",
		"BB",

		"AABBCCDD",
	}

	for _, reg := range regs {
		tmp := []byte(reg)
		ok := mt.Put([]byte(reg), tmp)
		if !ok {
			t.Error(reg)
		}
	}

	got := keyStrings(mt)

	want := []string{
		"AAAAAAAAAA",
		"AB",
		"ABC",
		"ABCD",
		"BCDE",
		"BCD",
		"BC",
		"AA",
		"AABB",
		"AABBCC",
		"AABBCCDD",
		"BBCCDDEE",
		"BBCCDD",
		"BBCC",
		"BB",
	}

	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("All() keys = %q want %q", got, want)
	}
	for _, vv := range got {
		t.Run("", func(t1 *testing.T) {
			got, _, _ := mt.Get([]byte(vv))
			if !bytes.Equal(got, []byte(vv)) {
				t.Errorf("Get() = %q, want %q", got, vv)
			}
		})
	}
}

func TestTrie_PutEmpty(t *testing.T) {
	mt := NewTrie[[]byte]()
	got := mt.Put(nil, nil)
	want := false
	if got != want {
		t.Errorf("Put(nil, nil) = %v want %v", got, want)
	}
}

// keyStrings returns the keys All yields, in its order.
func keyStrings[T any](mt *Trie[T]) []string {
	var keys []string
	mt.All()(func(k []byte, _ T) bool {
		keys = append(keys, string(k))
		return true
	})
	return keys
}

func TestTrie_PutBranchNode(t *testing.T) {
	mt := NewTrie[int]()
	puts := []string{"ab", "ac", "a"}
	for i, key := range puts {
		if !mt.Put([]byte(key), i+1) {
			t.Errorf("Put(%q) = false want true", key)
		}
	}
	for i, key := range puts {
		if got, _, ok := mt.Get([]byte(key)); !ok || got != i+1 {
			t.Errorf("Get(%q) = %v, %v want %v, true", key, got, ok, i+1)
		}
	}
	if got, want := keyStrings(mt), []string{"a", "ab", "ac"}; !reflect.DeepEqual(got, want) {
		t.Errorf("All() keys = %q want %q", got, want)
	}
	if mt.Size() != 3 || mt.Depth() != 2 {
		t.Errorf("Size(), Depth() = %v, %v want 3, 2", mt.Size(), mt.Depth())
	}
}

func TestTrie_PutOverwrite(t *testing.T) {
	tests := []struct {
		puts  []string
		keys  []string
		depth int
	}{
		{[]string{"a"}, []string{"a"}, 1},
		{[]string{"abc"}, []string{"abc"}, 3},
		{[]string{"a", "ab"}, []string{"a", "ab"}, 2},
		{[]string{"ab", "ac", "a"}, []string{"a", "ab", "ac"}, 2},
	}
	for _, tt := range tests {
		key := tt.puts[len(tt.puts)-1]
		t.Run(key, func(t *testing.T) {
			mt := NewTrie[int]()
			for i, k := range tt.puts {
				mt.Put([]byte(k), i+1)
			}
			if !mt.Put([]byte(key), -1) {
				t.Errorf("Put(%q) = false want true", key)
			}
			if got, _, ok := mt.Get([]byte(key)); !ok || got != -1 {
				t.Errorf("Get(%q) = %v, %v want -1, true", key, got, ok)
			}
			if got := keyStrings(mt); !reflect.DeepEqual(got, tt.keys) {
				t.Errorf("All() keys = %q want %q", got, tt.keys)
			}
			if mt.Size() != len(tt.puts) || mt.Depth() != tt.depth {
				t.Errorf("Size(), Depth() = %v, %v want %v, %v", mt.Size(), mt.Depth(), len(tt.puts), tt.depth)
			}
		})
	}
}

func TestTrie_PutCopiesKey(t *testing.T) {
	mt := NewTrie[int]()
	buf := []byte("abc")
	mt.Put(buf, 1)
	buf[1] = 'X'
	if _, _, ok := mt.Get([]byte("abc")); !ok {
		t.Error(`Get("abc") = false want true`)
	}
	if _, _, ok := mt.Get([]byte("aXc")); ok {
		t.Error(`Get("aXc") = true want false`)
	}
	if got, want := keyStrings(mt), []string{"abc"}; !reflect.DeepEqual(got, want) {
		t.Errorf("All() keys = %q want %q", got, want)
	}
}

func TestTrie_PutCopiesKeyAfterSplit(t *testing.T) {
	mt := NewTrie[int]()
	buf := []byte("abcd")
	mt.Put(buf, 1)
	copy(buf, "abef")
	mt.Put(buf, 2)
	buf[3] = 'X'
	if _, _, ok := mt.Get([]byte("abef")); !ok {
		t.Error(`Get("abef") = false want true`)
	}
	if _, _, ok := mt.Get([]byte("abeX")); ok {
		t.Error(`Get("abeX") = true want false`)
	}
	if got, want := keyStrings(mt), []string{"abcd", "abef"}; !reflect.DeepEqual(got, want) {
		t.Errorf("All() keys = %q want %q", got, want)
	}
}

func TestTrie_Get(t *testing.T) {
	mt := NewTrie[[]byte]()

	regs := []struct {
		name  string
		magic string
	}{
		{"http", "GET /"},
		{"other", "GGG /"},
		{"http", "POST /"},
		{"http", "PUT /"},
		{"http", "DELETE /"},
		{"other", "GET //"},
		{"other", "GET "},
	}

	for _, reg := range regs {
		tmp := []byte(reg.name)
		mt.Put([]byte(reg.magic), tmp)
	}

	tests := []struct {
		want string
		data string
	}{
		{"http", "GET /"},
		{"other", "GGG /"},
		{"http", "POST /"},
		{"http", "PUT /"},
		{"http", "DELETE /"},
		{"other", "GET //"},
		{"other", "GET /////////////"},
		{"other", "GET //index"},
		{"other", "GET "},
		{"http", "GET /index"},
		{"http", "POST /index"},
		{"http", "PUT /index"},
		{"http", "DELETE /index"},
		{"", ""},
		{"", "GET"},
		{"", "POST"},
		{"", "PUT"},
		{"", "DELETE"},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			got, _, _ := mt.Get([]byte(tt.data))
			if !bytes.Equal(got, []byte(tt.want)) {
				t.Errorf("Get(%q) = %q want %q", tt.data, got, tt.want)
			}
		})
	}
}

func TestTrie_String(t *testing.T) {
	mt := NewTrie[[]byte]()

	regs := []struct {
		name  string
		magic string
	}{
		{"http", "GET /"},
		{"other", "GGG /"},
		{"http", "POST /"},
		{"http", "PUT /"},
		{"http", "DELETE /"},
		{"other", "GET //"},
		{"other", "GET "},
	}

	for _, reg := range regs {
		tmp := []byte(reg.name)
		mt.Put([]byte(reg.magic), tmp)
	}
	t.Log(mt.String())
}

func pathKeys(n int) [][]byte {
	keys := make([][]byte, n)
	for i := range keys {
		keys[i] = []byte(fmt.Sprintf("/api/v%d/users/%d/profile", i%3, i))
	}
	return keys
}

func pathTrie(keys [][]byte) *Trie[int] {
	mt := NewTrie[int]()
	for i, k := range keys {
		mt.Put(k, i)
	}
	return mt
}

func BenchmarkTrie_GetLarge(b *testing.B) {
	keys := pathKeys(100000)
	mt := pathTrie(keys)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mt.Get(keys[i%len(keys)])
	}
}

// BenchmarkTrie_GetDeep looks up 32-byte keys over a two-letter alphabet:
// about 17 levels of branching followed by long compressed segments.
// BenchmarkTrie_GetLargeShuffled looks the keys up in random order: in
// insertion order, as BenchmarkTrie_GetLarge does, a lookup mostly reaches
// nodes the one before it just brought into the cache.
func BenchmarkTrie_GetLargeShuffled(b *testing.B) {
	keys := pathKeys(100000)
	mt := pathTrie(keys)
	keys = shuffledKeys(keys)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mt.Get(keys[i%len(keys)])
	}
}

// shuffledKeys returns keys in a random order that is the same on every run.
func shuffledKeys(keys [][]byte) [][]byte {
	out := append([][]byte(nil), keys...)
	r := mrand.New(mrand.NewSource(1))
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func BenchmarkTrie_GetDeep(b *testing.B) {
	r := mrand.New(mrand.NewSource(1))
	keys := make([][]byte, 100000)
	for i := range keys {
		keys[i] = make([]byte, 32)
		for j := range keys[i] {
			keys[i][j] = "ab"[r.Intn(2)]
		}
	}
	mt := pathTrie(keys)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mt.Get(keys[i%len(keys)])
	}
}

func BenchmarkTrie_AllLarge(b *testing.B) {
	mt := pathTrie(pathKeys(100000))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mt.All()(func([]byte, int) bool { return true })
	}
}

// BenchmarkTrie_AllLargeCompact is BenchmarkTrie_AllLarge for a trie that
// was compacted.
func BenchmarkTrie_AllLargeCompact(b *testing.B) {
	mt := pathTrie(pathKeys(100000))
	mt.Compact()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mt.All()(func([]byte, int) bool { return true })
	}
}

func BenchmarkTrie_BuildLarge(b *testing.B) {
	keys := pathKeys(100000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pathTrie(keys)
	}
}

// randomKey mostly draws from a small alphabet so keys share prefixes, and
// sometimes from all byte values so every bitmap word is used.
func randomKey(r *mrand.Rand, maxLen int) []byte {
	key := make([]byte, 1+r.Intn(maxLen))
	for i := range key {
		if r.Intn(4) == 0 {
			key[i] = byte(r.Intn(256))
		} else {
			key[i] = "abc"[r.Intn(3)]
		}
	}
	return key
}

// randomEntries returns random keys with values; later keys may repeat earlier ones.
func randomEntries(r *mrand.Rand, n int) (keys [][]byte, vals []int) {
	for i := 0; i < n; i++ {
		if i > 0 && r.Intn(10) == 0 {
			keys = append(keys, keys[r.Intn(i)])
		} else {
			keys = append(keys, randomKey(r, 8))
		}
		vals = append(vals, i)
	}
	return keys, vals
}

// refLongest returns the value of the longest key in ref that is a prefix of key.
func refLongest(ref map[string]int, key []byte) (val int, ok bool) {
	best := -1
	for k, v := range ref {
		if len(k) > best && bytes.HasPrefix(key, []byte(k)) {
			best, val, ok = len(k), v, true
		}
	}
	return val, ok
}

// randomQueries returns lookups around the stored keys and random ones.
func randomQueries(r *mrand.Rand, keys [][]byte) [][]byte {
	var queries [][]byte
	for _, k := range keys {
		queries = append(queries,
			k,
			k[:r.Intn(len(k)+1)],
			append(append([]byte(nil), k...), randomKey(r, 4)...),
			randomKey(r, 10),
		)
	}
	return queries
}

func TestTrie_RandomAgainstReference(t *testing.T) {
	for seed := int64(0); seed < 20; seed++ {
		r := mrand.New(mrand.NewSource(seed))
		keys, vals := randomEntries(r, 300)
		mt := NewTrie[int]()
		ref := map[string]int{}
		depth := 0
		for i, k := range keys {
			if seed%2 == 1 {
				// Every other trie has to move its nodes for each block it allocates.
				tighten(&mt.store)
			}
			if seed%4 >= 2 && i%29 == 7 {
				// And half of them are compacted now and then while they are built.
				mt.Compact()
			}
			mt.Put(k, vals[i])
			ref[string(k)] = vals[i]
			if len(k) > depth {
				depth = len(k)
			}
		}

		// Everything holds as the trie was built, and again once it is compacted.
		for _, compacted := range []bool{false, true} {
			if compacted {
				before := mt.String()
				mt.Compact()
				if after := mt.String(); after != before {
					t.Fatalf("seed %d: Compact() left %s want %s", seed, after, before)
				}
			}
			if mt.Size() != len(ref) || mt.Depth() != depth {
				t.Fatalf("seed %d: Size(), Depth() = %d, %d want %d, %d", seed, mt.Size(), mt.Depth(), len(ref), depth)
			}
			checkStore(t, &mt.store)
			if compacted {
				checkCompact(t, &mt.store)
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
					t.Errorf("seed %d: All() %q = %d want %d", seed, k, v, ref[string(k)])
				}
				return true
			})
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("seed %d: All() keys = %q want %q", seed, got, want)
			}

			for _, q := range randomQueries(r, keys) {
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
				for what, seq := range map[string]func(func([]byte, int) bool){"WithPrefix": mt.WithPrefix(q), "Prefixes": mt.Prefixes(q)} {
					wantKeys := under
					if what == "Prefixes" {
						wantKeys = over
					}
					gotKeys, gotVals := collect(seq)
					if !reflect.DeepEqual(gotKeys, wantKeys) {
						t.Fatalf("seed %d: %s(%q) keys = %q want %q", seed, what, q, gotKeys, wantKeys)
					}
					for i, k := range gotKeys {
						if gotVals[i] != ref[k] {
							t.Fatalf("seed %d: %s(%q) %q = %d want %d", seed, what, q, k, gotVals[i], ref[k])
						}
					}
				}

				val, n, ok := mt.Get(q)
				wantVal, wantOK := refLongest(ref, q)
				if val != wantVal || ok != wantOK {
					t.Fatalf("seed %d: Get(%q) = %d, %v want %d, %v", seed, q, val, ok, wantVal, wantOK)
				}
				// Values are indexes into keys, so keys[val] is the stored key that matched.
				wantN := 0
				if ok {
					wantN = len(keys[val])
				}
				if n != wantN {
					t.Fatalf("seed %d: Get(%q) n = %d want %d", seed, q, n, wantN)
				}
			}
		}
	}
}

func TestTrie_All(t *testing.T) {
	mt := NewTrie[int]()
	for i, k := range []string{"b", "ab", "a", "abc", "c", "bcd"} {
		mt.Put([]byte(k), i)
	}
	var keys []string
	var vals []int
	mt.All()(func(k []byte, v int) bool {
		keys = append(keys, string(k))
		vals = append(vals, v)
		return true
	})
	if want := []string{"a", "ab", "abc", "b", "bcd", "c"}; !reflect.DeepEqual(keys, want) {
		t.Errorf("All() keys = %q want %q", keys, want)
	}
	if want := []int{2, 1, 3, 0, 5, 4}; !reflect.DeepEqual(vals, want) {
		t.Errorf("All() values = %v want %v", vals, want)
	}

	for stop := 1; stop <= len(keys); stop++ {
		var got []string
		mt.All()(func(k []byte, v int) bool {
			got = append(got, string(k))
			return len(got) < stop
		})
		if !reflect.DeepEqual(got, keys[:stop]) {
			t.Errorf("All() stopping after %d keys = %q want %q", stop, got, keys[:stop])
		}
	}

	NewTrie[int]().All()(func(k []byte, v int) bool {
		t.Errorf("All() on an empty trie yielded %q", k)
		return true
	})
}

// collect returns the keys and values that seq yields, copying each key.
func collect(seq func(yield func(k []byte, v int) bool)) (keys []string, vals []int) {
	seq(func(k []byte, v int) bool {
		keys = append(keys, string(k))
		vals = append(vals, v)
		return true
	})
	return keys, vals
}

// stops checks that seq yields the keys want, and stops when told to after
// each number of them.
func stops(t *testing.T, what string, seq func(yield func(k []byte, v int) bool), want []string) {
	t.Helper()
	if got, _ := collect(seq); !reflect.DeepEqual(got, want) {
		t.Errorf("%s keys = %q want %q", what, got, want)
	}
	for stop := 1; stop <= len(want); stop++ {
		var got []string
		seq(func(k []byte, v int) bool {
			got = append(got, string(k))
			return len(got) < stop
		})
		if !reflect.DeepEqual(got, want[:stop]) {
			t.Errorf("%s stopping after %d keys = %q want %q", what, stop, got, want[:stop])
		}
	}
}

func TestTrie_WithPrefix(t *testing.T) {
	keys := []string{"b", "ab", "a", "abc", "abd", "abcde", "c", "bcd", "/api/v1/x", "/api/v2/y", "/apx"}
	mt := NewTrie[int]()
	for i, k := range keys {
		mt.Put([]byte(k), i)
	}
	all, vals := collect(mt.All())
	for _, prefix := range []string{
		"", "a", "ab", "abc", "abcd", "abcde", "abcdef", "abx", "b", "bc", "bcd", "bd", "c", "x",
		// One that ends in the bytes a node compresses, at their end, and
		// past them, and ones at odds with those bytes.
		"/", "/ap", "/api/", "/api/v", "/api/v1", "/api/v1/x", "/api/v1/xy", "/api/v3", "/apx", "/apy", "/x", "/ax", "/api/x",
	} {
		var want []string
		var wantVals []int
		for i, k := range all {
			if strings.HasPrefix(k, prefix) {
				want, wantVals = append(want, k), append(wantVals, vals[i])
			}
		}
		stops(t, fmt.Sprintf("WithPrefix(%q)", prefix), mt.WithPrefix([]byte(prefix)), want)
		if _, got := collect(mt.WithPrefix([]byte(prefix))); !reflect.DeepEqual(got, wantVals) {
			t.Errorf("WithPrefix(%q) values = %v want %v", prefix, got, wantVals)
		}
	}

	NewTrie[int]().WithPrefix([]byte("a"))(func(k []byte, v int) bool {
		t.Errorf("WithPrefix() on an empty trie yielded %q", k)
		return true
	})
}

func TestTrie_Prefixes(t *testing.T) {
	mt := NewTrie[int]()
	for i, k := range []string{"a", "abc", "abcd", "abd", "b", "/api/", "/api/v1/"} {
		mt.Put([]byte(k), i)
	}
	tests := []struct {
		key  string
		want []string
		vals []int
	}{
		{"", nil, nil},
		{"a", []string{"a"}, []int{0}},
		{"ab", []string{"a"}, []int{0}},
		{"abcde", []string{"a", "abc", "abcd"}, []int{0, 1, 2}},
		{"abd", []string{"a", "abd"}, []int{0, 3}},
		{"abx", []string{"a"}, []int{0}},
		{"ba", []string{"b"}, []int{4}},
		{"c", nil, nil},
		// Short of the bytes a node compresses, and at odds with them.
		{"/api", nil, nil},
		{"/apx/v1/", nil, nil},
		{"/api/v1/users", []string{"/api/", "/api/v1/"}, []int{5, 6}},
		{"/api/v2/users", []string{"/api/"}, []int{5}},
	}
	for _, tt := range tests {
		key := []byte(tt.key)
		stops(t, fmt.Sprintf("Prefixes(%q)", tt.key), mt.Prefixes(key), tt.want)
		if _, got := collect(mt.Prefixes(key)); !reflect.DeepEqual(got, tt.vals) {
			t.Errorf("Prefixes(%q) values = %v want %v", tt.key, got, tt.vals)
		}
		// Each is the start of key itself, with no room for more.
		mt.Prefixes(key)(func(k []byte, v int) bool {
			if &k[0] != &key[0] || cap(k) != len(k) {
				t.Errorf("Prefixes(%q) yielded %q with cap %d want key[:%d] with no more", tt.key, k, cap(k), len(k))
			}
			return true
		})
	}

	NewTrie[int]().Prefixes([]byte("a"))(func(k []byte, v int) bool {
		t.Errorf("Prefixes() on an empty trie yielded %q", k)
		return true
	})
}
