# LR909: group already-selected adjacent payloads before frame decode

- [ThinkAhead, FAST 2026](https://www.usenix.org/system/files/fast26-chen.pdf), §§3.1–3.2: repeated image launches made history-guided preloading plausible in that workload; block size trades pull overhead against cold-read delay. ZeroS3 has no such reuse evidence for this path. Price bytes within the current demand first, not cross-request predictions.
- [PolarStore, FAST 2026](https://www.usenix.org/system/files/fast26-hu.pdf), §3.3.3: co-locating per-page redo with its own storage architecture reduces separate reads, with an explicit space cost on conventional SSDs. This experiment does not change placement, flush, page shape or compression.
- [RASK, FAST 2026](https://www.usenix.org/system/files/fast26-zhao.pdf), §§3.2–3.3: measured contiguous writes informed a larger indexing unit. Here the stored offsets are known, but that says nothing about physical seek savings. Price envelope calls and CAS-piece visits separately.

## Hosted geometry screen

`node lr909/ranges.js` or call `lr909()` in a hosted JS runner.
Five envelope shapes, eight alignment offsets, four piece layouts,
and every nonempty selection/cache-miss mask give **40,800** exact
cases. Strict adjacency merged **22,464** cases, removing **41,280**
logical reads and **40,326** modeled piece visits without fetching
any extra payload bytes. **415** of the merged cases had no reduction
in piece visits. All 8,160 gapped cases retained individual reads.
The largest merged scratch buffer was 65,536 bytes; oversized
individual stock reads were not touched.

A piece visit means intersection of an abstract piece with a
logical read, not measured I/O. `pieceSeq` caches its last
span and can use a verified whole piece, a restartable span,
or a mix. Native cost can be flat or reverse when a merged
range changes span-vs-whole treatment. Require actual request
read/byte counts in cold ranged and whole modes, exact decoded
bytes, mixed eligible/cached/gapped inputs, and advisory failure
fallback. Do not change selection or extend across gaps.
