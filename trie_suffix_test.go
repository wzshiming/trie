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

func ExampleSuffixTrie() {
	mt := NewSuffixTrie[string]()
	mt.Put([]byte(".com"), "com")
	mt.Put([]byte(".example.com"), "example")

	for _, host := range []string{"www.example.com", "golang.com", "example.org"} {
		val, _, ok := mt.Get([]byte(host))
		fmt.Printf("%s: %q %v\n", host, val, ok)
	}
	// Output:
	// www.example.com: "example" true
	// golang.com: "com" true
	// example.org: "" false
}

func ExampleSuffixTrie_Get() {
	mt := NewSuffixTrie[string]()
	mt.Put([]byte(".example.com"), "example")

	for _, host := range []string{"www.example.com", "api.v2.example.com", "example.org"} {
		val, n, ok := mt.Get([]byte(host))
		fmt.Printf("%s: %q %v, subdomain %q\n", host, val, ok, host[:len(host)-n])
	}
	// Output:
	// www.example.com: "example" true, subdomain "www"
	// api.v2.example.com: "example" true, subdomain "api.v2"
	// example.org: "" false, subdomain "example.org"
}

func ExampleSuffixTrie_WithSuffix() {
	mt := NewSuffixTrie[string]()
	mt.Put([]byte("www.example.com"), "www")
	mt.Put([]byte("api.example.com"), "api")
	mt.Put([]byte("example.org"), "org")

	mt.WithSuffix([]byte(".example.com"))(func(k []byte, v string) bool {
		fmt.Printf("%s: %q\n", k, v)
		return true
	})
	// Output:
	// api.example.com: "api"
	// www.example.com: "www"
}

func ExampleSuffixTrie_Suffixes() {
	mt := NewSuffixTrie[string]()
	mt.Put([]byte(".com"), "com")
	mt.Put([]byte(".example.com"), "example")
	mt.Put([]byte(".org"), "org")

	mt.Suffixes([]byte("www.example.com"))(func(k []byte, v string) bool {
		fmt.Printf("%s: %q\n", k, v)
		return true
	})
	// Output:
	// .com: "com"
	// .example.com: "example"
}

func reversed(s []byte) []byte {
	out := make([]byte, len(s))
	for i, c := range s {
		out[len(s)-1-i] = c
	}
	return out
}

func suffixTrie(keys ...string) *SuffixTrie[int] {
	mt := NewSuffixTrie[int]()
	for i, k := range keys {
		mt.Put([]byte(k), i)
	}
	return mt
}

// suffixAll returns the keys and values of mt in All order, copying each key.
func suffixAll(mt *SuffixTrie[int]) (keys []string, vals []int) {
	mt.All()(func(k []byte, v int) bool {
		keys = append(keys, string(k))
		vals = append(vals, v)
		return true
	})
	return keys, vals
}

func TestSuffixTrie_Get(t *testing.T) {
	mt := NewSuffixTrie[string]()
	regs := []struct {
		name string
		key  string
	}{
		{"com", ".com"},
		{"example", ".example.com"},
		{"www", "www.example.com"},
		{"org", ".org"},
		{"go", ".go"},
		{"test", "_test.go"},
		{"m", "m"},
	}
	for _, reg := range regs {
		if !mt.Put([]byte(reg.key), reg.name) {
			t.Errorf("Put(%q) = false want true", reg.key)
		}
	}

	tests := []struct {
		want string
		ok   bool
		data string
	}{
		{"com", true, ".com"},
		{"com", true, "golang.com"},
		{"example", true, ".example.com"},
		{"example", true, "api.example.com"},
		{"com", true, "wwwexample.com"},
		{"www", true, "www.example.com"},
		{"www", true, "a.www.example.com"},
		{"example", true, "ww.example.com"},
		{"org", true, "example.org"},
		{"go", true, "trie.go"},
		{"test", true, "trie_test.go"},
		{"test", true, "_test.go"},
		{"go", true, "test.go"},
		{"m", true, "m"},
		{"m", true, "com"},
		{"m", true, "xcom"},
		{"", false, ""},
		{"", false, "org"},
		{"", false, ".com."},
		{"", false, "go"},
		{"", false, ".example.co"},
	}
	for _, tt := range tests {
		t.Run(tt.data, func(t *testing.T) {
			got, _, ok := mt.Get([]byte(tt.data))
			if got != tt.want || ok != tt.ok {
				t.Errorf("Get(%q) = %q, %v want %q, %v", tt.data, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestSuffixTrie_PutEmpty(t *testing.T) {
	mt := NewSuffixTrie[int]()
	if mt.Put(nil, 1) || mt.Put([]byte{}, 1) {
		t.Error("Put of an empty key = true want false")
	}
	if _, _, ok := mt.Get(nil); ok || mt.Size() != 0 || mt.Depth() != 0 {
		t.Errorf("after empty puts Get(nil) ok = %v, Size() = %d, Depth() = %d want false, 0, 0", ok, mt.Size(), mt.Depth())
	}
}

func TestSuffixTrie_PutOverwrite(t *testing.T) {
	mt := suffixTrie("bc", "abc", "c")
	if !mt.Put([]byte("bc"), -1) {
		t.Error(`Put("bc") = false want true`)
	}
	if got, _, ok := mt.Get([]byte("xbc")); !ok || got != -1 {
		t.Errorf(`Get("xbc") = %v, %v want -1, true`, got, ok)
	}
	if mt.Size() != 3 || mt.Depth() != 3 {
		t.Errorf("Size(), Depth() = %v, %v want 3, 3", mt.Size(), mt.Depth())
	}
}

func TestSuffixTrie_PutCopiesKey(t *testing.T) {
	mt := NewSuffixTrie[int]()
	buf := []byte("abcd")
	mt.Put(buf, 1)
	copy(buf, "xycd")
	mt.Put(buf, 2)
	buf[0] = 'Z'
	mt.Put([]byte("q"), 3)
	want := map[string]bool{"abcd": true, "xycd": true, "q": true, "Zycd": false, "cd": false}
	for key, wantOK := range want {
		if _, _, ok := mt.Get([]byte(key)); ok != wantOK {
			t.Errorf("Get(%q) ok = %v want %v", key, ok, wantOK)
		}
	}
	if got, _ := suffixAll(mt); !reflect.DeepEqual(got, []string{"abcd", "xycd", "q"}) {
		t.Errorf("All() keys = %q want %q", got, []string{"abcd", "xycd", "q"})
	}
}

func TestSuffixTrie_All(t *testing.T) {
	mt := suffixTrie("b", "ba", "a", "cba", "c", "dcb")
	keys, vals := suffixAll(mt)
	if want := []string{"a", "ba", "cba", "b", "dcb", "c"}; !reflect.DeepEqual(keys, want) {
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

	NewSuffixTrie[int]().All()(func(k []byte, v int) bool {
		t.Errorf("All() on an empty trie yielded %q", k)
		return true
	})
}

func TestSuffixTrie_String(t *testing.T) {
	got := suffixTrie(".com", ".example.com", ".org").String()
	t.Log(got)
	// Keys are shown as they were put, not as they are walked.
	for _, key := range []string{".com", ".example.com", ".org"} {
		if want := fmt.Sprintf("key:  %v %q\n", []byte(key), key); !strings.Contains(got, want) {
			t.Errorf("String() does not contain %q", want)
		}
	}
}

// refLongestSuffix returns the value of the longest key in ref that is a suffix of key.
func refLongestSuffix(ref map[string]int, key []byte) (val int, ok bool) {
	best := -1
	for k, v := range ref {
		if len(k) > best && bytes.HasSuffix(key, []byte(k)) {
			best, val, ok = len(k), v, true
		}
	}
	return val, ok
}

func TestSuffixTrie_RandomAgainstReference(t *testing.T) {
	for seed := int64(0); seed < 20; seed++ {
		r := mrand.New(mrand.NewSource(seed))
		keys, vals := randomEntries(r, 300)
		mt := NewSuffixTrie[int]()
		mirror := NewTrie[int]()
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
			mirror.Put(reversed(k), vals[i])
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
			// A suffix trie is node for node the mirror image of the trie of the reversed keys.
			if !mirrored(shapeOf(mirror.mapping()), suffixShapeOf(mt.mapping())) {
				t.Fatalf("seed %d: mapping = %s want the mirror image of %s", seed, mt, mirror)
			}
			var want []string
			for k := range ref {
				want = append(want, k)
			}
			sort.Slice(want, func(i, j int) bool {
				return bytes.Compare(reversed([]byte(want[i])), reversed([]byte(want[j]))) < 0
			})
			got, gotVals := suffixAll(mt)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("seed %d: All() keys = %q want %q", seed, got, want)
			}
			for i, k := range got {
				if gotVals[i] != ref[k] {
					t.Errorf("seed %d: All() %q = %d want %d", seed, k, gotVals[i], ref[k])
				}
			}

			// randomQueries extends keys at their end; reversing makes them share suffixes instead.
			for _, q := range randomQueries(r, keys) {
				for _, q := range [][]byte{q, reversed(q)} {
					// The keys that q is a suffix of, and those that are suffixes of q.
					var under, over []string
					for _, k := range want {
						if bytes.HasSuffix([]byte(k), q) {
							under = append(under, k)
						}
					}
					for n := 1; n <= len(q); n++ {
						if _, ok := ref[string(q[len(q)-n:])]; ok {
							over = append(over, string(q[len(q)-n:]))
						}
					}
					for what, seq := range map[string]func(func([]byte, int) bool){"WithSuffix": mt.WithSuffix(q), "Suffixes": mt.Suffixes(q)} {
						wantKeys := under
						if what == "Suffixes" {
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
					wantVal, wantOK := refLongestSuffix(ref, q)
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
}

func BenchmarkSuffixTrie_GetLarge(b *testing.B) {
	keys := pathKeys(100000)
	mt := NewSuffixTrie[int]()
	for i, k := range keys {
		mt.Put(k, i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mt.Get(keys[i%len(keys)])
	}
}

// BenchmarkSuffixTrie_GetLargeShuffled looks the keys up in random order,
// as BenchmarkTrie_GetLargeShuffled does.
func BenchmarkSuffixTrie_GetLargeShuffled(b *testing.B) {
	keys := pathKeys(100000)
	mt := NewSuffixTrie[int]()
	for i, k := range keys {
		mt.Put(k, i)
	}
	keys = shuffledKeys(keys)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mt.Get(keys[i%len(keys)])
	}
}

func BenchmarkSuffixTrie_BuildLarge(b *testing.B) {
	keys := pathKeys(100000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mt := NewSuffixTrie[int]()
		for i, k := range keys {
			mt.Put(k, i)
		}
	}
}

func BenchmarkSuffixTrie_AllLarge(b *testing.B) {
	mt := NewSuffixTrie[int]()
	for i, k := range pathKeys(100000) {
		mt.Put(k, i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mt.All()(func([]byte, int) bool { return true })
	}
}

// BenchmarkSuffixTrie_AllLargeCompact is BenchmarkSuffixTrie_AllLarge for a
// trie that was compacted.
func BenchmarkSuffixTrie_AllLargeCompact(b *testing.B) {
	mt := NewSuffixTrie[int]()
	for i, k := range pathKeys(100000) {
		mt.Put(k, i)
	}
	mt.Compact()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mt.All()(func([]byte, int) bool { return true })
	}
}

func TestSuffixTrie_WithSuffix(t *testing.T) {
	mt := suffixTrie("b", "ba", "a", "cba", "dba", "edcba", "c", "dcb", "x.example.com", "y.sample.com", ".net")
	all, vals := suffixAll(mt)
	for _, suffix := range []string{
		"", "a", "ba", "cba", "dcba", "edcba", "fedcba", "xba", "b", "cb", "dcb", "db", "c", "x",
		// One that starts in the bytes a node compresses, at their start,
		// and before them, and ones at odds with those bytes.
		"m", "com", ".com", "ample.com", "xample.com", ".example.com", "x.example.com", "yx.example.com", "z.example.com", ".net", "x.net",
		"xm", "xom", ".cxm", "xmple.com",
	} {
		var want []string
		var wantVals []int
		for i, k := range all {
			if strings.HasSuffix(k, suffix) {
				want, wantVals = append(want, k), append(wantVals, vals[i])
			}
		}
		stops(t, fmt.Sprintf("WithSuffix(%q)", suffix), mt.WithSuffix([]byte(suffix)), want)
		if _, got := collect(mt.WithSuffix([]byte(suffix))); !reflect.DeepEqual(got, wantVals) {
			t.Errorf("WithSuffix(%q) values = %v want %v", suffix, got, wantVals)
		}
	}

	NewSuffixTrie[int]().WithSuffix([]byte("a"))(func(k []byte, v int) bool {
		t.Errorf("WithSuffix() on an empty trie yielded %q", k)
		return true
	})
}

func TestSuffixTrie_Suffixes(t *testing.T) {
	mt := suffixTrie("a", "cba", "dcba", "dba", "b", ".com", ".example.com")
	tests := []struct {
		key  string
		want []string
		vals []int
	}{
		{"", nil, nil},
		{"a", []string{"a"}, []int{0}},
		{"ba", []string{"a"}, []int{0}},
		{"edcba", []string{"a", "cba", "dcba"}, []int{0, 1, 2}},
		{"dba", []string{"a", "dba"}, []int{0, 3}},
		{"xba", []string{"a"}, []int{0}},
		{"ab", []string{"b"}, []int{4}},
		{"c", nil, nil},
		// Short of the bytes a node compresses, and at odds with them.
		{"com", nil, nil},
		{".example.xom", nil, nil},
		{"www.example.com", []string{".com", ".example.com"}, []int{5, 6}},
		{"www.sample.com", []string{".com"}, []int{5}},
	}
	for _, tt := range tests {
		key := []byte(tt.key)
		stops(t, fmt.Sprintf("Suffixes(%q)", tt.key), mt.Suffixes(key), tt.want)
		if _, got := collect(mt.Suffixes(key)); !reflect.DeepEqual(got, tt.vals) {
			t.Errorf("Suffixes(%q) values = %v want %v", tt.key, got, tt.vals)
		}
		// Each is the end of key itself, with no room for more.
		mt.Suffixes(key)(func(k []byte, v int) bool {
			if &k[len(k)-1] != &key[len(key)-1] || cap(k) != len(k) {
				t.Errorf("Suffixes(%q) yielded %q with cap %d want key[%d:] with no more", tt.key, k, cap(k), len(key)-len(k))
			}
			return true
		})
	}

	NewSuffixTrie[int]().Suffixes([]byte("a"))(func(k []byte, v int) bool {
		t.Errorf("Suffixes() on an empty trie yielded %q", k)
		return true
	})
}
