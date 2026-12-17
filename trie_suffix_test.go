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

func TestSuffixTrie_Mapping(t *testing.T) {
	mt := suffixTrie(".com", ".example.com", "www.example.com")
	root := mt.Mapping()
	if got, want := root.String(), mt.String(); got != want {
		t.Errorf("Mapping().String() = %q want %q", got, want)
	}

	// Each stored key ends in the mapping reached through the one before it.
	_, com, _ := mt.Get([]byte(".com"))
	_, example, _ := mt.Get([]byte(".example.com"))
	_, www, _ := mt.Get([]byte("www.example.com"))
	if com != root || example == nil || example == com || www == nil || www == example {
		t.Fatalf("Get() currents = %p, %p, %p with root %p, want the root then two deeper mappings", com, example, www, root)
	}

	tests := []struct {
		key     string
		val     int
		current *SuffixMapping[int]
		ok      bool
	}{
		{"golang.com", 0, com, true},
		{"wwwexample.com", 0, com, true},
		{"api.example.com", 1, example, true},
		{"ww.example.com", 1, example, true},
		{"a.www.example.com", 2, www, true},
		{"example.org", 0, nil, false},
		{"", 0, nil, false},
	}
	for _, tt := range tests {
		val, current, ok := root.Get([]byte(tt.key))
		if val != tt.val || current != tt.current || ok != tt.ok {
			t.Errorf("Mapping().Get(%q) = %d, %p, %v want %d, %p, %v", tt.key, val, current, ok, tt.val, tt.current, tt.ok)
		}
	}

	// A current matches keys from the node it holds, without the ".com" that led to it.
	if val, current, ok := example.Get([]byte(".example")); val != 1 || current != example || !ok {
		t.Errorf(`current of ".example.com" Get(".example") = %d, %p, %v want 1, %p, true`, val, current, ok, example)
	}
	if val, current, ok := example.Get([]byte("www.example")); val != 2 || current != www || !ok {
		t.Errorf(`current of ".example.com" Get("www.example") = %d, %p, %v want 2, %p, true`, val, current, ok, www)
	}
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
			mt.Put(k, vals[i])
			mirror.Put(reversed(k), vals[i])
			ref[string(k)] = vals[i]
			if len(k) > depth {
				depth = len(k)
			}
		}

		if mt.Size() != len(ref) || mt.Depth() != depth {
			t.Fatalf("seed %d: Size(), Depth() = %d, %d want %d, %d", seed, mt.Size(), mt.Depth(), len(ref), depth)
		}
		// A suffix trie is node for node the mirror image of the trie of the reversed keys.
		if !mirrored(shapeOf(&mirror.mapping), suffixShapeOf(&mt.mapping)) {
			t.Fatalf("seed %d: mapping = %s want the mirror image of %s", seed, &mt.mapping, &mirror.mapping)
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
				val, current, ok := mt.Get(q)
				wantVal, wantOK := refLongestSuffix(ref, q)
				if val != wantVal || ok != wantOK {
					t.Fatalf("seed %d: Get(%q) = %d, %v want %d, %v", seed, q, val, ok, wantVal, wantOK)
				}
				// Values are indexes into keys, so keys[val] is the stored key that matched.
				// It ends at the same node whether or not q has bytes before it.
				var wantCurrent *SuffixMapping[int]
				if ok {
					_, wantCurrent, _ = mt.Get(keys[val])
				}
				if current != wantCurrent || ok != (current != nil) {
					t.Fatalf("seed %d: Get(%q) current = %p want %p, the current for %q", seed, q, current, wantCurrent, keys[val])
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
