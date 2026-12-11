# MA1280: stream staged index proof against an already-kept inventory

Stand-alone experiment on MA1257 with 48, 704 and 2,304 actual rows
compacted into sealed cold packs. Stock validation and streamed
comparison both keep the validated original inventory live. The
streamed arm checks original identity, structural validation/index
CRC, equality of every staged row, embedded sidecar hash/parse and the
first record through the verified origin overlay. Original validation
supplies exact duplicate detection without a second retained inventory.

| Rows | Stock → streamed allocated bytes per proof | Median wall |
|---:|---:|---:|
| 48 | 26,473 → 23,252 | 142 → 137 µs |
| 704 | 108,017 → 60,270 | 243 → 167 µs |
| 2,304 | 297,084 → 142,398 | 445 → 365 µs |

Seven interleaved pairs, ten repeats per arm, 420 exact validated
proof passes and three signed range samples on the resulting stubs.
Early fixtures kept small chunks loose; compacting them explicitly
into the owned cold tier fixed the coverage, and the test now asserts
physical records before timing.

No product default. Savings are conditional on the original rows
already being available: holding their full slice through publication
could spend much of the retained-memory benefit. Measure complete
publication and lifetime before selecting an integrated variant.
