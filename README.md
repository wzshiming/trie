# trie

[![Test](https://github.com/wzshiming/trie/actions/workflows/test.yml/badge.svg)](https://github.com/wzshiming/trie/actions/workflows/test.yml)
[![GoDoc](https://godoc.org/github.com/wzshiming/trie?status.svg)](https://godoc.org/github.com/wzshiming/trie)
[![GitHub license](https://img.shields.io/github/license/wzshiming/trie.svg)](https://github.com/wzshiming/trie/blob/master/LICENSE)

Trie is a Compressed Prefix Tree Implementation in Golang Generic.

- `Put` is not safe to run concurrently with any other operation on the same trie.
- Once construction is finished, read-only operations on the trie (`Get`, `Walk`, `All`, `Keys`, `Size`, `Depth`, `String`, `MatchWithReader`) may run concurrently.
- `Put` copies the key; the caller keeps ownership of the passed slice.
- `Get` returns the value of the longest stored key that is a prefix of the lookup key.
- `All` visits keys in ascending order and is an `iter.Seq2` that can stop early. `Walk` and `Keys` are deprecated in favour of `All`.
- There is no deletion; removing keys means building a new trie.

## Suffix trie

`SuffixTrie` matches keys from their end instead of their start, for example to route host names by domain or file names by extension.

```go
mt := trie.NewSuffixTrie[string]()
mt.Put([]byte(".com"), "com")
mt.Put([]byte(".example.com"), "example")

val, _, ok := mt.Get([]byte("www.example.com")) // "example", true
val, _, ok = mt.Get([]byte("golang.com"))       // "com", true
val, _, ok = mt.Get([]byte("example.org"))      // "", false
```

- `Get` returns the value of the longest stored key that is a suffix of the lookup key.
- `All` visits keys in ascending order of the reversed keys, so keys that share a suffix are adjacent.
- `Mapping` and the `current` returned by `Get` are a `SuffixMapping`, whose `Get` matches suffixes as well.
- `Put`, `Size`, `Depth` and `String` behave as on `Trie`, and the same concurrency rules apply.
- There is no `MatchWithReader`, as a suffix is only known where the data ends, and no `Walk` or `Keys`; use `All`.

## License

Licensed under the MIT License. See [LICENSE](https://github.com/wzshiming/trie/blob/master/LICENSE) for the full license text.
