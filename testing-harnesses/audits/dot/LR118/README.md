# LR118: independent page compression vs dictionaries and groups
Produce real native immutable pages from two adjacent releases each of jq, cmark, LZ4, and Litestream. The larger check uses 57 newly emitted curl pages and 20 libarchive pages from the pinned release pairs. Unchanged paths retain their original object state; old pages may train a dictionary but do not count as new payload. Charge each dictionary once, not just compressed output. Decode and hash every encoded page and grouped extent against the exact original bytes.

| Family | Newly emitted raw B | Independent default DEFLATE B | Savings |
|---|---:|---:|---:|
| jq | 30,612 | 26,352 | 13.9% |
| cmark | 10,418 | 9,230 | 11.4% |
| LZ4 | 18,322 | 16,221 | 11.5% |
| Litestream | 4,036 | 3,539 | 12.3% |
| curl | 301,431 | 270,416 | 10.3% |
| libarchive | 102,860 | 91,427 | 11.1% |

Independent default is the simplest candidate: Huffman-only never met the 5% gate and BestSpeed saved less. An older 256 B prefix dictionary gained less than one percentage point over default on the two larger checks; it lost on cmark and Litestream, and its lifecycle would need another independent binding. The full 32 KiB dictionary lost to default on both larger checks after charging its bytes, despite stronger gross compression. Do not adopt a dictionary default based on gross savings.

Grouping at 64 KiB squeezed held-out curl from about 270 KB to 264 KB and libarchive from 91 KB to 88 KB, but for a uniformly chosen page it read about 11.3× and 10.1× more encoded bytes than independent frames, respectively, assuming no group cache. Even the 16 KiB case costs roughly 2.6–2.8× isolated wire for a few kilobytes more file savings. The reported bytes are encoded payload plus conservative framing, not a physical pack or signed read time. Encode/decode timings in the receipts are exploratory per fixture, not service latency.

**Verdict:** promote independent default deflate, no dictionary, to an audit artifact experiment, not a production feature. Require a physical-block win and compare fresh decode, reused buffers, and low/repeated page reuse while retaining page proofs and bounded lengths.
