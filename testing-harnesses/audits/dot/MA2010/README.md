# MA2010: profile the clean integer remote index projection

Repeated LR640's phase-only comparison with the qualified integer
payload starts, not the uint32 prototype. Under the real parsed
contents, exact hits and misses remained unchanged.

| Valid wire index | Estimated representation, stock → clean | Allocations per 1,000 parses |
| --- | ---: | ---: |
| 3,216-byte raw | 3,984 → 3,432 B | 816,000 → 224,000 B |
| 1,792-byte raw | 2,280 → 1,952 B | 496,000 → 176,000 B |
| 44,240-byte blocked | 46,728 → 44,800 B | 2,736,000 → 592,000 B |

The estimate excludes the shared cache's key and node metadata.
These are parser/lookup measurements, not RSS or end-to-end
reads and not changes to the disk-stored index. Reproduce on the
MA2009 patched DF79 package with its stock comparison file,
ma2010_test.go, and the TestMA2010CleanIndexProjectionPhase test.
