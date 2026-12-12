# MA2247: Measure live buffers independently of the origin heap
Repeat the MA2244 forced-GC diagnostic with a separate real ZeroS3 process
serving the signed origin requests. Keep signed heap deltas and compare paired
maxima across all objects at two checkpoints. Each lane uses three rounds of the
2 MiB threshold with bundles, 4 MiB singleton threshold with unchanged bundles,
and the latter with one whole upload buffer deliberately rooted until verification
returns. All 18 offloads had identical current/history bytes and native artifacts.

| Lane | 4 MiB minus 2 MiB, after PUT / after verification | Deliberately retained minus normal 4 MiB |
|--|--:|--:|
| zstd | +58,992 / +59,744 bytes | +2,425,552 / +2,437,224 bytes |
| curl | -608 / +11,856 bytes | +4,209,240 / +4,209,192 bytes |

Values are medians of paired differences, not process peak or a production RSS
bound. The deliberately rooted control separates cleanly and shows the assay
would detect an erroneously retained full upload. Forced GC excludes its use as
a timing benchmark. This supports qualifying 4 MiB independently, not making
unbounded uploads eligible or assuming behavior under constrained memory.
