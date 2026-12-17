package trie

import (
	"bytes"
	"fmt"
	"io"
	mrand "math/rand"
	"strings"
	"testing"
	"testing/iotest"
)

type entry struct{ key, handler string }

type spyReader struct {
	io.Reader
	calls, empty int
}

func (spy *spyReader) Read(buf []byte) (int, error) {
	spy.calls++
	if len(buf) == 0 {
		spy.empty++
	}
	return spy.Reader.Read(buf)
}

func newTrie(entries []entry) *Trie[string] {
	mt := NewTrie[string]()
	for _, ent := range entries {
		mt.Put([]byte(ent.key), ent.handler)
	}
	return mt
}

func TestTrie_MatchWithReader(t *testing.T) {
	cmux := []entry{
		{"GET ", "http"}, {"HEAD ", "http"}, {"POST ", "http"}, {"PUT ", "http"},
		{"PRI * HTTP/2.0", "http2"}, {"SSH-", "ssh"},
		{"\x16\x03\x01", "tls"}, {"\x05\x01", "socks5"}, {"\x05\x02", "socks5"},
	}
	overlap := []entry{{"GET ", "get"}, {"GET /x", "getx"}}
	tests := []struct {
		name    string
		entries []entry
		reader  io.Reader
		handler string
		prefix  string
		err     error
		calls   int
	}{
		{"http truncated at depth", cmux, strings.NewReader("GET / HTTP/1.1\r\n"), "http", "GET / HTTP/1.1", nil, 1},
		{"exact GET no eof read", cmux, strings.NewReader("GET "), "http", "GET ", nil, 1},
		{"exact http2 no eof read", cmux, strings.NewReader("PRI * HTTP/2.0"), "http2", "PRI * HTTP/2.0", nil, 1},
		{"http2 byte at a time", cmux, iotest.OneByteReader(strings.NewReader("PRI * HTTP/2.0\r\nSM")), "http2", "PRI * HTTP/2.0", nil, 14},
		{"tls byte at a time", cmux, iotest.OneByteReader(bytes.NewReader([]byte{0x16, 0x03, 0x01, 0x00, 0xf5})), "tls", "\x16\x03\x01", nil, 3},
		{"socks5 byte at a time", cmux, iotest.OneByteReader(bytes.NewReader([]byte{0x05, 0x02, 0x00, 0x01})), "socks5", "\x05\x02", nil, 2},
		{"socks5 whole", cmux, bytes.NewReader([]byte{0x05, 0x01, 0x00}), "socks5", "\x05\x01\x00", nil, 1},
		{"ssh bytes with eof", cmux, iotest.DataErrReader(strings.NewReader("SSH-2.0-x")), "ssh", "SSH-2.0-x", nil, 1},
		{"ssh bytes with timeout", cmux, iotest.DataErrReader(io.MultiReader(strings.NewReader("SSH-2.0-x"), iotest.ErrReader(iotest.ErrTimeout))), "ssh", "SSH-2.0-x", nil, 1},
		{"exact http2 timeout reader", cmux, iotest.TimeoutReader(strings.NewReader("PRI * HTTP/2.0")), "http2", "PRI * HTTP/2.0", nil, 1},
		{"no match", cmux, strings.NewReader("XYZ"), "", "XYZ", ErrNotFound, 1},
		{"empty reader", cmux, strings.NewReader(""), "", "", io.EOF, 1},
		{"incomplete then eof", cmux, strings.NewReader("GET"), "", "GET", io.EOF, 2},
		{"incomplete with eof", cmux, iotest.DataErrReader(strings.NewReader("GET")), "", "GET", io.EOF, 1},
		{"incomplete then timeout", cmux, io.MultiReader(strings.NewReader("GET"), iotest.ErrReader(iotest.ErrTimeout)), "", "GET", iotest.ErrTimeout, 2},
		{"zero read terminates", cmux, io.MultiReader(strings.NewReader("GET"), iotest.ErrReader(nil)), "", "GET", ErrNotFound, 2},
		{"longer overlap", overlap, iotest.OneByteReader(strings.NewReader("GET /xyz")), "getx", "GET /x", nil, 6},
		{"shorter overlap diverges", overlap, iotest.OneByteReader(strings.NewReader("GET /yz")), "get", "GET /y", nil, 6},
		{"shorter overlap then eof", overlap, strings.NewReader("GET /"), "get", "GET /", io.EOF, 2},
		{"shorter overlap then timeout", overlap, io.MultiReader(strings.NewReader("GET /"), iotest.ErrReader(iotest.ErrTimeout)), "get", "GET /", iotest.ErrTimeout, 2},
		{"shorter overlap with timeout", overlap, iotest.DataErrReader(io.MultiReader(strings.NewReader("GET /"), iotest.ErrReader(iotest.ErrTimeout))), "get", "GET /", iotest.ErrTimeout, 1},
		{"shorter overlap then zero read", overlap, io.MultiReader(strings.NewReader("GET /"), iotest.ErrReader(nil)), "get", "GET /", nil, 2},
		{"zero handler", []entry{{"GET ", ""}}, strings.NewReader("GET /"), "", "GET ", nil, 1},
		{"empty trie", nil, strings.NewReader("GET "), "", "", ErrNotFound, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mt := newTrie(tt.entries)
			spy := &spyReader{Reader: tt.reader}
			handler, prefix, err := mt.MatchWithReader(spy)
			if handler != tt.handler || string(prefix) != tt.prefix || err != tt.err {
				t.Errorf("MatchWithReader() = %q, %q, %v want %q, %q, %v", handler, prefix, err, tt.handler, tt.prefix, tt.err)
			}
			if spy.calls != tt.calls || spy.empty != 0 || len(prefix) > mt.Depth() {
				t.Errorf("reads = %d, empty reads = %d, len(prefix) = %d want %d, 0, <= %d", spy.calls, spy.empty, len(prefix), tt.calls, mt.Depth())
			}
		})
	}
}

// chunkReader returns data in chunks of the given sizes, cycling through them.
type chunkReader struct {
	data  []byte
	sizes []int
	i     int
}

func (c *chunkReader) Read(buf []byte) (int, error) {
	if len(c.data) == 0 {
		return 0, io.EOF
	}
	n := c.sizes[c.i%len(c.sizes)]
	c.i++
	if n > len(buf) {
		n = len(buf)
	}
	if n > len(c.data) {
		n = len(c.data)
	}
	n = copy(buf, c.data[:n])
	c.data = c.data[n:]
	return n, nil
}

// refMatchWithReader is MatchWithReader rescanning everything read so far
// against ref after every read.
func refMatchWithReader(ref map[string]int, depth int, r io.Reader) (handler int, prefix []byte, err error) {
	if len(ref) == 0 {
		return handler, nil, ErrNotFound
	}
	more := func(p []byte) bool {
		for k := range ref {
			if len(k) > len(p) && bytes.HasPrefix([]byte(k), p) {
				return true
			}
		}
		return false
	}
	off := 0
	prefix = make([]byte, depth)
	for {
		count, err := r.Read(prefix[off:])
		off += count
		if count > 0 && !more(prefix[:off]) {
			break
		}
		if err != nil {
			handler, _ = refLongest(ref, prefix[:off])
			return handler, prefix[:off], err
		}
		if count == 0 {
			break
		}
	}
	handler, ok := refLongest(ref, prefix[:off])
	if !ok {
		return handler, prefix[:off], ErrNotFound
	}
	return handler, prefix[:off], nil
}

func TestTrie_MatchWithReaderRandomAgainstReference(t *testing.T) {
	for seed := int64(0); seed < 20; seed++ {
		r := mrand.New(mrand.NewSource(seed))
		keys, vals := randomEntries(r, 100)
		mt := NewTrie[int]()
		ref := map[string]int{}
		for i, k := range keys {
			mt.Put(k, vals[i])
			ref[string(k)] = vals[i]
		}
		for _, q := range randomQueries(r, keys) {
			sizes := make([]int, 1+r.Intn(4))
			for i := range sizes {
				sizes[i] = 1 + r.Intn(4)
			}
			dataErr := r.Intn(2) == 0
			reader := func() io.Reader {
				var cr io.Reader = &chunkReader{data: q, sizes: sizes}
				if dataErr {
					cr = iotest.DataErrReader(cr)
				}
				return cr
			}
			handler, prefix, err := mt.MatchWithReader(reader())
			wantHandler, wantPrefix, wantErr := refMatchWithReader(ref, mt.Depth(), reader())
			if handler != wantHandler || !bytes.Equal(prefix, wantPrefix) || err != wantErr {
				t.Fatalf("seed %d: MatchWithReader(%q, chunks %v, dataErr %v) = %d, %q, %v want %d, %q, %v",
					seed, q, sizes, dataErr, handler, prefix, err, wantHandler, wantPrefix, wantErr)
			}
		}
	}
}

func BenchmarkTrie_MatchWithReaderOneByte(b *testing.B) {
	for _, depth := range []int{16, 64, 256} {
		b.Run(fmt.Sprint(depth), func(b *testing.B) {
			key := strings.Repeat("a", depth)
			mt := NewTrie[int]()
			mt.Put([]byte(key), 1)
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				mt.MatchWithReader(iotest.OneByteReader(strings.NewReader(key)))
			}
		})
	}
}
