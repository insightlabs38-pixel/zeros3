# Owned loose-file filter and lazy probe scratch (DF126 follow-through)

Pinned DF127 `16e2c0091e15e3f84b175f8d3c3f247f2bf6212c`. Native looseCompressible is passed an owned mutable candidate slice from its sole maintenance caller, which replaces that slice with the result. The existing filter creates a separate growable survivor slice and, even for entirely cached decisions, constructs a new pack compressor and probe buffer. Candidate compacts survivors into the input backing array (append never overtakes the range-loop read index; early admitted remainder uses overlapping append), returns nil for no survivors, and clones only a sparse result below quarter-capacity in a large backing array. Probe buffer and compressor are allocated only on the first actual unknown-file probe. All known decisions, ordering, existing 64-file early sample rule, checkpoint, probe cap, deferred scheduling and verification of eventual packed bytes remain the same.

Native cached-decision fixture (0,64,5,000,100,000 entries; none/all/half/one-in-ten survivors) compares exact ordered candidate values and zero unnecessary probes/deferrals. A/B and in-place-only ablation in code. Three runs per arm on bounded native fixture, measured calls exclude restoring the owned candidate slice after each iteration. Large counts model the cached decision vector; no million-file actual IO claim.

| cached candidate entries / kept fraction | stock B/op | in-place only B/op | in-place + lazy B/op |
|---|---:|---:|---:|
| 1k / all | 930,816 | 756,608 | 0 |
| 100k / all | 41,235,456 | 756,608 | 0 |
| 100k / half | 20,788,224 | 756,608 | 0 |
| 100k / one tenth | 4,150,272 | 1,477,504 | 720,896 |
| 1M / all | 392,508,416 | 756,608 | 0 |
| 1M / half | 200,291,328 | 756,608 | 0 |
| 1M / one tenth | 41,235,456 | 7,957,376 | 7,200,768 |

The one-tenth retained allocation is intentional to release the original large backing array. Timing varied on the shared host: cached all-kept 1M median 554→224ms, half-kept 202→301ms, one-tenth 180→221ms. These mixed CPU results do not establish a universal latency gain; the scoped elimination of repeated large allocations and unused compressor scratch is the primary evidence. **Accepted.** Independent exact replay engine blob `1b7268e9a29f573d4a8e24d9d42f64d05edaa93b`; seven ordinary/seven outer-retire native focused cases passed (new oracle, DF101/116/125/126 native loose packing, economic/probe and continuation controls). No new format or selector.
