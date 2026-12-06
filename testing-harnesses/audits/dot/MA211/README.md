# MA211: Smaller V4 checkpoint writer buffer

**EFFECTIVE**: keep the 64 KiB buffer. The file image, hashes, ordering,
fsync, atomic publish and old-generation ownership are unchanged.
The lazy dictionary remains a tested preview, not selected.

| Native publication | Stock → bounded allocation | Median time |
|---|---:|---:|
| 512 objects, inherited only | 1.26 → 0.28 MB | 1.94 → 1.66 ms |
| 4,096 objects, inherited only | 2.06 → 1.08 MB | 3.97 → 2.76 ms |
| 4,096 wide dictionary, inherited only | 3.00 → 2.02 MB | 4.06 → 4.34 ms |
| 16,384 objects, inherited only | 3.60 → 2.62 MB | 8.01 → 7.09 ms |
| 16,384, wide dictionary, modified tail | 4.38 → 3.40 MB | 10.68 → 7.63 ms |

575 publications across all seven fixtures, with matched SHA-256 per
fixture across five native binaries and 43,625 post-publication object
checks. Heap is cumulative Go allocation; there is no universal elapsed
time claim. On 1.24 MB output, metered file Write calls were 2, 5, 19
for 1 MiB, 256 KiB and 64 KiB, with the exact same byte count. At
39.7 KB each needed one write. These are Go writer-call measurements;
kernel syscall tracing was unavailable. Retest on a slower volume
and much larger checkpoint before adopting live.

Dictionary deferral saved ~284 KB only for the stress table with all
4,096 entries inherited. For ordinary dictionary it saved roughly
272 B; even one update can build the lookup. Corrected pilot and
combined candidate retained with version ordering, older reader lifetime
and archived body checks. See PILOT.md for the first draft failure.

Exact 64 KiB source passed model, journal binding, namespace concurrent
publication/failure, process publication cuts, older-reader and historical
body checks, and DF45 identity under race in 30.578 s. Standalone build,
single-file vet and zero-fuzz patch application passed.
