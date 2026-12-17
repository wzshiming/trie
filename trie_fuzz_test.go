package trie

import (
	"bytes"
	"io"
	"reflect"
	"sort"
	"testing"
)

// fuzzItems splits data into items, each a length byte (mod 16) followed by that many bytes.
func fuzzItems(data []byte) [][]byte {
	var items [][]byte
	for len(data) != 0 {
		n := int(data[0]) % 16
		data = data[1:]
		if n > len(data) {
			n = len(data)
		}
		items = append(items, data[:n])
		data = data[n:]
	}
	return items
}

// fuzzCap truncates fuzz inputs. The references are quadratic in the input
// size; capping it keeps each run fast while still building tries of about
// 100 keys.
func fuzzCap(keyData, queryData []byte) ([]byte, []byte) {
	if len(keyData) > 512 {
		keyData = keyData[:512]
	}
	if len(queryData) > 128 {
		queryData = queryData[:128]
	}
	return keyData, queryData
}

// fuzzEncode is the inverse of fuzzItems, for seeding the corpus.
func fuzzEncode(items ...string) []byte {
	var data []byte
	for _, item := range items {
		data = append(data, byte(len(item)))
		data = append(data, item...)
	}
	return data
}

// FuzzTrie puts the keys encoded in keyData, then checks the trie against
// brute-force references, using the keys and the queries encoded in queryData.
func FuzzTrie(f *testing.F) {
	f.Add(fuzzEncode("GET /", "GET //", "POST /", "PUT /", "GET "), fuzzEncode("GET /index", "GET", "PO", "GET //x"))
	f.Add(fuzzEncode("a", "ab", "abc", "b", "ab"), fuzzEncode("abcd", "", "ac", "b"))
	f.Add(fuzzEncode("\x00", "\x00\xff", "\xff", "\x7f\x80", ""), fuzzEncode("\x00\xff\x00", "\x80", "\xff\xff"))
	f.Add(fuzzEncode("\x16\x03\x01", "\x05\x01", "\x05\x02", "SSH-", "PRI * HTTP/2.0"), fuzzEncode("\x16\x03\x01\x00", "\x05\x03", "SSH-2.0", "PRI *"))

	f.Fuzz(func(t *testing.T, keyData, queryData []byte) {
		keyData, queryData = fuzzCap(keyData, queryData)
		keys := fuzzItems(keyData)
		mt := NewTrie[int]()
		ref := map[string]int{}
		depth := 0
		for i, k := range keys {
			if got, want := mt.Put(k, i), len(k) != 0; got != want {
				t.Fatalf("Put(%q) = %v want %v", k, got, want)
			}
			if len(k) == 0 {
				continue
			}
			ref[string(k)] = i
			if len(k) > depth {
				depth = len(k)
			}
		}
		if mt.Size() != len(ref) || mt.Depth() != depth {
			t.Fatalf("Size(), Depth() = %d, %d want %d, %d", mt.Size(), mt.Depth(), len(ref), depth)
		}

		var wantKeys, gotKeys []string
		for k := range ref {
			wantKeys = append(wantKeys, k)
		}
		sort.Strings(wantKeys)
		mt.All()(func(k []byte, v int) bool {
			gotKeys = append(gotKeys, string(k))
			if v != ref[string(k)] {
				t.Errorf("All() %q = %d want %d", k, v, ref[string(k)])
			}
			return true
		})
		if !reflect.DeepEqual(gotKeys, wantKeys) {
			t.Fatalf("All() keys = %q want %q", gotKeys, wantKeys)
		}

		queries := append(fuzzItems(queryData), keys...)
		for _, k := range keys {
			queries = append(queries, append(append([]byte(nil), k...), queryData...))
		}
		for _, q := range queries {
			val, current, ok := mt.Get(q)
			wantVal, wantOK := refLongest(ref, q)
			if val != wantVal || ok != wantOK {
				t.Fatalf("Get(%q) = %d, %v want %d, %v", q, val, ok, wantVal, wantOK)
			}
			// Values are indexes into keys, so keys[val] is the stored key that matched.
			var wantCurrent *Mapping[int]
			if ok {
				_, wantCurrent, _ = mt.Get(keys[val])
			}
			if current != wantCurrent || ok != (current != nil) {
				t.Fatalf("Get(%q) current = %p want %p", q, current, wantCurrent)
			}

			for _, sizes := range [][]int{{1}, {len(q) + 1}, {2, 3}} {
				reader := func() io.Reader { return &chunkReader{data: q, sizes: sizes} }
				handler, prefix, err := mt.MatchWithReader(reader())
				wantHandler, wantPrefix, wantErr := refMatchWithReader(ref, depth, reader())
				if handler != wantHandler || !bytes.Equal(prefix, wantPrefix) || err != wantErr {
					t.Fatalf("MatchWithReader(%q, chunks %v) = %d, %q, %v want %d, %q, %v",
						q, sizes, handler, prefix, err, wantHandler, wantPrefix, wantErr)
				}
			}
		}
	})
}

// FuzzSuffixTrie puts the keys encoded in keyData, then checks the suffix trie
// against brute-force references and against a Trie of the reversed keys,
// using the keys and the queries encoded in queryData.
func FuzzSuffixTrie(f *testing.F) {
	f.Add(fuzzEncode(".com", ".example.com", "example.com", ".org", ".com"), fuzzEncode("www.example.com", "golang.com", "example.org", "com"))
	f.Add(fuzzEncode(".gz", ".tar.gz", ".go", "a", "ba", "cba"), fuzzEncode("x.tar.gz", "y.gz", "z.g", "dcba", ""))
	f.Add(fuzzEncode("\x00", "\xff\x00", "\xff", "\x80\x7f", ""), fuzzEncode("\x00\xff\x00", "\x80", "\xff\xff"))

	f.Fuzz(func(t *testing.T, keyData, queryData []byte) {
		keyData, queryData = fuzzCap(keyData, queryData)
		keys := fuzzItems(keyData)
		mt := NewSuffixTrie[int]()
		mirror := NewTrie[int]()
		ref := map[string]int{}
		depth := 0
		for i, k := range keys {
			if got, want := mt.Put(k, i), len(k) != 0; got != want {
				t.Fatalf("Put(%q) = %v want %v", k, got, want)
			}
			if len(k) == 0 {
				continue
			}
			mirror.Put(reversed(k), i)
			ref[string(k)] = i
			if len(k) > depth {
				depth = len(k)
			}
		}
		if mt.Size() != len(ref) || mt.Depth() != depth {
			t.Fatalf("Size(), Depth() = %d, %d want %d, %d", mt.Size(), mt.Depth(), len(ref), depth)
		}
		// A suffix trie is node for node the trie of the reversed keys.
		if !reflect.DeepEqual(&mt.mapping, &mirror.mapping) {
			t.Fatalf("mapping = %s want %s", &mt.mapping, &mirror.mapping)
		}

		var wantKeys []string
		for k := range ref {
			wantKeys = append(wantKeys, k)
		}
		sort.Slice(wantKeys, func(i, j int) bool {
			return bytes.Compare(reversed([]byte(wantKeys[i])), reversed([]byte(wantKeys[j]))) < 0
		})
		gotKeys, gotVals := suffixAll(mt)
		if !reflect.DeepEqual(gotKeys, wantKeys) {
			t.Fatalf("All() keys = %q want %q", gotKeys, wantKeys)
		}
		for i, k := range gotKeys {
			if gotVals[i] != ref[k] {
				t.Errorf("All() %q = %d want %d", k, gotVals[i], ref[k])
			}
		}
		stop := len(queryData) % (len(wantKeys) + 1)
		var stopped []string
		mt.All()(func(k []byte, v int) bool {
			stopped = append(stopped, string(k))
			return len(stopped) != stop
		})
		if stop != 0 && !reflect.DeepEqual(stopped, wantKeys[:stop]) {
			t.Fatalf("All() stopping after %d keys = %q want %q", stop, stopped, wantKeys[:stop])
		}

		queries := append(fuzzItems(queryData), keys...)
		for _, k := range keys {
			queries = append(queries, append(append([]byte(nil), queryData...), k...))
		}
		for _, q := range queries {
			val, ok := mt.Get(q)
			wantVal, wantOK := refLongestSuffix(ref, q)
			if val != wantVal || ok != wantOK {
				t.Fatalf("Get(%q) = %d, %v want %d, %v", q, val, ok, wantVal, wantOK)
			}
		}
	})
}
