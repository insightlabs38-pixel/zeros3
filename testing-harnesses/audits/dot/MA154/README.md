# MA154: do not start native coding for an already doomed record

A fresh cold encoder used to allocate six match tables even when the
existing gate rejected every viable block. Find the first admitted block
before native setup. A raw prefix that already cannot fit the unchanged
limit stops immediately. On a later over-limit result, do not copy or
hash bytes that cannot be emitted. No histogram threshold, fallback,
dictionary, table, checksum or successful stored byte changed.

| Fresh attempt | Original allocated | Selected allocated |
|---|---:|---:|
| One rejected 64 KiB block | 2.75 MB | 1.08 MB |
| Four rejected blocks | 3.41 MB | 1.53 MB |
| Tiny impossible table | 1.62 MB | 0.023 MB |

Over nine runs of all 53 real high-H0 LR92 records using one reused
compressor, allocation fell 3.04→1.36 MB, matched elapsed 0.726×, and
not one matcher/native table buffer was initialized. All of its
3,429,845 output bytes and codecs were unchanged.

Warm positive input allocated the same, with timing mixed across the
fixed and rotated samples; this is not a general native codec speed claim.
All retained-byte comparisons are compressor workspace, not disk bytes
or whole-process RSS. Independently isolated limits, matcher, raw-copy,
and block-SHA controls are preserved. Only the combined proven-frontier
patch is selected for the audit chain.
