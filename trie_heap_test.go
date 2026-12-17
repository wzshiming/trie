package trie

import (
	"runtime"
	"testing"
)

// heapAfterGC returns the bytes of heap in use after a full collection.
func heapAfterGC() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

// BenchmarkTrie_GCLarge times a full garbage collection with a large trie
// live, and reports the heap the trie holds as heap-B/key.
func BenchmarkTrie_GCLarge(b *testing.B) {
	keys := pathKeys(100000)
	before := heapAfterGC()
	mt := pathTrie(keys)
	held := heapAfterGC() - before
	// The trie copies the keys. They are kept until here, or they would be
	// collected along the way and their heap counted against it; and no
	// longer, or marking them would be most of each collection timed.
	n := len(keys)
	runtime.KeepAlive(keys)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runtime.GC()
	}
	b.StopTimer()
	runtime.KeepAlive(mt)
	b.ReportMetric(float64(held)/float64(n), "heap-B/key")
}

// BenchmarkSuffixTrie_GCLarge is BenchmarkTrie_GCLarge for a SuffixTrie.
func BenchmarkSuffixTrie_GCLarge(b *testing.B) {
	keys := pathKeys(100000)
	before := heapAfterGC()
	mt := NewSuffixTrie[int]()
	for i, k := range keys {
		mt.Put(k, i)
	}
	held := heapAfterGC() - before
	n := len(keys)
	runtime.KeepAlive(keys)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runtime.GC()
	}
	b.StopTimer()
	runtime.KeepAlive(mt)
	b.ReportMetric(float64(held)/float64(n), "heap-B/key")
}

// BenchmarkTrie_CompactLarge times compacting a large trie as it was built,
// and reports the heap the compact trie holds as heap-B/key.
func BenchmarkTrie_CompactLarge(b *testing.B) {
	keys := pathKeys(100000)
	before := heapAfterGC()
	mt := pathTrie(keys)
	mt.Compact()
	held := heapAfterGC() - before
	runtime.KeepAlive(mt)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		mt := pathTrie(keys)
		b.StartTimer()
		mt.Compact()
	}
	b.ReportMetric(float64(held)/float64(len(keys)), "heap-B/key")
}

// BenchmarkSuffixTrie_CompactLarge is BenchmarkTrie_CompactLarge for a SuffixTrie.
func BenchmarkSuffixTrie_CompactLarge(b *testing.B) {
	keys := pathKeys(100000)
	build := func() *SuffixTrie[int] {
		mt := NewSuffixTrie[int]()
		for i, k := range keys {
			mt.Put(k, i)
		}
		return mt
	}
	before := heapAfterGC()
	mt := build()
	mt.Compact()
	held := heapAfterGC() - before
	runtime.KeepAlive(mt)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		mt := build()
		b.StartTimer()
		mt.Compact()
	}
	b.ReportMetric(float64(held)/float64(len(keys)), "heap-B/key")
}
