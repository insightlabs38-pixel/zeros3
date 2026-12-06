# LR108: inspect exact inventory costs in portable snapshot bundles

**Finding: split manifest proof from inventory work.** Native export
unmarshals each source manifest twice per visit (not two equivalent
SHA checks), then sorts all chunk occurrences before removing repeated
digests. Thin export saves transfer bytes without removing both
inventories. Profile those as distinct opportunities, not a new format.

| Sealed native shape | Occurrences / unique | Full / legacy delta / changes-only bytes |
|---|---:|---:|
| Copy-rich | 6,083 / 98 | 6,875,635 / 584,271 / 288,079 |
| Mixed | 1,125 / 190 | 12,973,887 / 391,067 / 288,076 |
| Unique | 197 / 197 | 12,904,028 / 321,208 / 288,076 |

Copy-rich target planning took median 3.99 ms and allocated 3.41 MB;
a separate replay of the manifest emission pass took 2.12 ms and
2.37 MB. Thin export took 8.29 ms and 7.12 MB despite emitting only
288 KB. Unique thin export took 1.24 ms. Verification used real
base manifest and CAS readability callbacks; every wire form parsed
successfully and repeated native export bytes matched the fixture.

Exact inventory models, not end-to-end: at 1,048,576 occurrences and
4,096 distinct digests, the 8,192-entry capped fold with original sort
fallback on P4 used 0.782 MB versus 37.75 MB of allocations and
34.70 versus 260.48 ms. On 524,288 unique rows it paid 20.16 versus
18.87 MB and 210.44 versus 190.29 ms. Prefix partition alone accelerated
unique sorting to 144.46 ms at the original allocation volume; applying
prefix partition *after* allocating a full fallback vector doubled
allocation. A single early cap was robust across drift in correctness,
not unconditionally faster. Balanced sorted runs moved too many bytes.

All alternatives returned identical ordered digests and lengths,
including abrupt uniqueness drift, and refused an inconsistent length
across windows. Allocations exclude generated fixture input and are
not RSS. No engine change in LR108. MA171 will test one-pass source
decode and early pruning independently in the native bundle path.
