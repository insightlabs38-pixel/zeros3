# MA2044: real first signed read with an overfull prior cache
DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Compared the exact old one-at-a-time directory scan with MA2040's
actual bounded-64 implementation. Preseeded local cache files
occupy twice the configured budget. The first authenticated 4 KiB
response fills one remote page and waits for the disk cache
admission; all eight responses were exact.

| Prior files | Stock first read | Bounded first read | Directory scans |
| --- | ---: | ---: | ---: |
| 1,024 | 159–164 ms | 10–16 ms | 564 → 9 |
| 4,096 | 3.32–3.36 s | 65–69 ms | 2,253 → 36 |

Same eviction counts, charged bytes after cleanup, and one real
16 KiB remote GET in every matched pair. This is an intentionally
over-budget cold-start fixture, not the cost of ordinary warm hits
or a claim about all restarts. Bounded patch already qualified at
MA2040; this adds timing evidence from the user-visible read path.

Use MA2018 explicit ext4 fixture helper and the diagnostic generator
with MA2040 source. Run TestMA2044FirstSignedReadOverfullPersistentCache.
