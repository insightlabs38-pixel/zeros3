# MA2772: material whole-verify savings on an actual history

Clone the valid MA2761 store. Append 36 generations of the same
valid pins through the native writer, without changing the 1,536
real objects. The result has 56,832 record frames and four full
sealed groups at the default 1 MiB target. On reopen the seed
proves all final generations, object bytes and deep verification.

Across 18 native stock/direct/reuse replays, all 1,536 authorities,
full shallow/deep reports and physical group digests matched.
Reusing the bounded extent buffer lowered whole verification
allocations in every pair:

| Whole verify | Stock | Direct read | Reused scratch |
|---|---:|---:|---:|
| Shallow | 95.58 MB | 87.14 MB | 81.54 MB (−14.7%) |
| Deep | 81.56 MB | 73.11 MB | 67.52 MB (−17.2%) |

Shallow paired elapsed/CPU were 0.936×/0.929× (five wins each);
deep 0.858×/0.852× (four each). This is a history-heavy shape,
not a universal verify latency claim. MA2766's smaller real
stores show much smaller end-to-end allocation changes.
Preserve the proof and qualify reuse independently of any
optional parser-side allocation optimization.
