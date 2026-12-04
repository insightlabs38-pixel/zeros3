# MA27: full and delta bundle export, cursor and legacy copy

**INTERMEDIATE.** Final integrated native and race qualification underway. Reviewed DF33 source lines 52470–54423. The reusable stack changes verification plumbing, scratch space, and private migration staging, not format or trust. It retains the immutable native manifest identity and CRC/SHA proofs, record order, totals, atomic flush/sync/rename, object hash and final legacy destination verification.

| Benchmarked path | Evidence |
|---|---|
| 256-object catalog full export | Initial stack −33.2% time, −17.7% B/op. Five-pair decomposition plus direct digest decode: −41.3% time, −19.4% B/op. One parse is removed during planning; emission reads the same bytes and still hashes them. |
| 256-object catalog planning | One-parse arm −8.2% allocated bytes; direct fixed-width digest arm −3.4%. The combined arm −11.7%. |
| Atomic writer alone | 128 KiB instead of 1 MiB; approximately −87.4% allocation at 512 B, 96 KiB and 4 MiB. Native export also includes planning, hashing, data reads, and syncing; isolated cost is not the end-to-end result. |
| Verified legacy copy | Batching the already source-verified chunks into the private destination cut migration time 17.3% on distinct bodies, 17.9% on larger distinct bodies and 31.6% on shared bodies, all five paired measurements. Total allocations were nearly flat in B, fewer allocation calls. |
| Dense chunk-plan alternative | Stable output with ~8.9K actual occurrences and 271 unique chunks. Both native plan cases allocated ~9.6–9.8% less; full export only ~1.5% less and time mixed. Keep as an alternative, not in the selected stack. |

**What did not generalize.** Unconditional map-first planning on 262,144 unique chunks grew from 9.44 to 51.4 MB of allocated bytes. It is much better when there are only 128 unique chunks, but native manifest I/O and parse dominate. The density gate avoided the worst unique-only synthetic cost but adds sample overhead. The journal comparator allocates another ~1.05 MB for a 4,096-record healthy store when an older cursor needs rechecking; timing was noisy. Keep the full prefix proof, and consider exact reusable scan state in a distinct audit. No salvage actions were executed.

The shared fixtures cover five real Store shapes and three legacy-copy burden mixes. Stock and candidate produce the same 30 full/delta/changes-only wire digests, lengths and counters, with compression off/on. The full export is also read through the native parser. All patches stay under the audit tree. See [review map](REVIEW.tsv), [reproduction](REPRODUCE.md), [decomposed export data](raw/variants-paired.tsv), and [migration evidence](raw/migration-paired.tsv).
