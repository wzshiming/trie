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
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runtime.GC()
	}
	b.StopTimer()
	// The trie copies the keys, so they would be collected along the way
	// and their heap counted against it.
	runtime.KeepAlive(keys)
	runtime.KeepAlive(mt)
	b.ReportMetric(float64(held)/float64(len(keys)), "heap-B/key")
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
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runtime.GC()
	}
	b.StopTimer()
	runtime.KeepAlive(keys)
	runtime.KeepAlive(mt)
	b.ReportMetric(float64(held)/float64(len(keys)), "heap-B/key")
}
