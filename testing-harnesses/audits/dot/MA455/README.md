# MA455: backward Huffman reads
**Buffered lookahead: not selected.** The original re-loads a little-endian word for every symbol. A 64-bit byte-aligned window eliminates most reloads without touching storage encoding, verifies unchanged output and stream accounting, but is not a reliable workload improvement in Go. nginx level 9 isolated Huffman improved in both process orders (8–36%); curl level 3 regressed ~6% in both. Actual parse moved in both directions under substantial host noise, and allocation was unchanged. No throughput claim for the storage engine.

Base is the selected DF49 overlay `5c28820eead7f5248225849c8c23af1a99b3262227c8e6d57614d5a0252d08ac`; tested buffered source `63ac616e0dfe031fae514ac5173a612a3a8f0f3bf374288ee6c3cc17a9457434`. Scope: `repZSnewRevReader`, `get`, `peek`, `decodeStream`, one/four-stream dispatch, and actual parser/replay paths. The preserved patch carries no new dependency or wire format.

## Reproduce
1. Obtain the four release archives identified in raw/originals.sha256 from [Lua](https://www.lua.org/ftp/), [nginx](https://nginx.org/en/download.html), [zlib](https://zlib.net/), and [curl](https://curl.se/download/). See LR241 for curl's verified signature.
2. Use `python3 make-fixtures.py /absolute/releases /absolute/fixtures` with zstd 1.5.7; `cd /absolute/fixtures; sha256sum -c /absolute/MA455/raw/fixtures.sha256`.
3. Add ma455_entropy_test.go to the exact Go package, export MA455_INPUT to the fixture directory, and run `go test -run '^TestMA455Entropy$' -v -count=1` in each source variant. Each of eight real frames matched original plaintext, rebuilt the exact compressed input, and independently matched stock Huffman stream results for exact/short/long output lengths across their actual streams.
4. On Go 1.27.0, run `go test -run '^$' -bench '^BenchmarkMA455Entropy' -cpu=1 -benchmem -benchtime=120ms -count=2` in A/B then B/A order. Compare the concatenated receipts per variant with compare_go_bench.py. Parse explicitly disables the independent sequence model to isolate this region.

Next independent question: the reverse-reader constructor allocates exactly 32 B per isolated Huffman stream (48–212 such streams per fixture). Test a by-value constructor, not a wider buffered-lookup rewrite. FSE row memory, the sequence predictor, and two-symbol lookup are separate experiments.
