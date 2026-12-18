# Object LIST cursor storage, zero pages and pending errors

Three related native changes, tested independently before they were composed:

- Keep the already-owned key or CommonPrefix string for the continuation and repeated-group check; never borrow the namespace iterator's mutable byte buffers. On a real reopened 4,608-object fixture with 700-byte flat keys, flat pages of 1,000 went **0.501 → 0.459 ms**, 64-row pages **30.65 → 28.75 µs**, and the seven-row tail **5.44 → 4.51 µs**. All three beat both stock flanks in all three brackets. The flat calls allocated ~1,536 fewer bytes; prefix groups had smaller allocation savings and timings were less uniform.
- Empty pages need neither an object view nor an overlay snapshot. Keep the bucket and pre-recorded namespace error checks in their original order under the store lock. Direct calls went **674 → 78 ns** and **1,138 → 10 B/op**. In three brackets alternating a zero-limit listing with each of 256 durable new objects, the stock overlay epoch advanced 256 times; the candidate advanced it zero times, and median total allocations fell from ~3.59 to 2.51 MB. Writer p95 was faster in two rounds and slower in one; this is not an end-to-end writer-latency claim.
- When a grouped seek follows a read that already observed a pending namespace-table error, preserve that error instead of discarding the old iterator. A benign internal sentinel test failed with the old seek and passed with the guard. The usual grouped response stayed exact. No change to other early-return policies.

The separate bucket-count capacity hint saved about 34.8 KB on a wide flat page but did not beat both timings in any bracket; it is not carried. The comparison-operator research is independent and is not included in this change.

The integrated engine matched 18 signed XML bodies in normal and race, including escaping, URL encoding, mixed delimiters, cursor resumes, empty and missing-prefix pages. The fixture is committed and reopened once; scope includes exact externally visible responses, not headers. Producer identity, source map, both Linux builds and byte-exact cumulative replay are separate receipts. The last combined qualification was on the earlier LIST milestone, not this new engine.

[Exact and benchmark fixture](object-list/screen_test.go.txt) · [independent source edits](object-list/arms.py) · [full A/B/A output](object-list/screen.log) · [summary](object-list/screen-summary.txt) · [writer probe](object-list/zero-writer_test.go.txt) · [writer results](object-list/zero-writer.log) · [signed proof](object-list/signed.sha256).
