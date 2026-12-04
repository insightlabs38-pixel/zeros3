# MA26: verify snapshots and journals without oversized scratch

**EFFECTIVE.** Three focused research patches on qualified DF32 923d85ad: hash the exact portable snapshot in descriptor-only reads without materializing another frame, size the flat file read from the opened descriptor, and give journal inspection a size-aware reader cap. No snapshot schema, persistent bytes, restore ordering, checksum proof, watermark or commit behavior changes.

| Measured path | Evidence |
|---|---|
| Signed eight-snapshot catalog, 1,024 rows each | Exact response bytes; −37.4% allocation and −10.4% time in paired tests of the stronger portable-proof writer |
| Paged 8,192-row descriptor-only read | −17.6% allocation; timing mixed, not a blanket speedup |
| Flat 8,192-row descriptor-only read | −23.8% allocation on the independent bounded file reader |
| Legacy 64-record journal inspect | 1.11 MB/op down to 69 KB/op, −93.8% allocation |
| Grouped 8,192-record journal inspect | 1.11 MB/op down to 320 KB/op, −71.1% allocation; paired time +5.3% in fixed-work follow-up (+7.1% in the initial screen) |

These are process allocations (not RSS, durable bytes or a production benchmark). Descriptor-only reads retain all native page order/parent/full SHA checks and the exact native portable SHA, including original CRC32C. Full portable requests still receive the byte-identical frame. The reader binds stat and bytes to the same open file, keeps the old maximum extent, and makes no change to publication. The journal reader sizing applies only to inspection; ordinary replay callers still allocate their existing 1 MiB reader.

**Compared, not selected.** A scatter SHA over already marshaled JSON saved 19% on the eight-snapshot catalog, before the stronger writer avoided that payload copy too. Streaming summaries to avoid retaining all row arrays kept exact JSON but did not improve total allocation or timing consistently over the verified digest-only path. Additional generic read-ahead duplicated native buffering; combining it with one-pass SHA lost on grouped journals. Single-pass SHA alone was narrow and carries read-error ordering questions, so it stays a research alternative. The open/stat-only control mostly moved syscalls without saving the large flat read. Keeping the original 1 MiB ceiling but sizing only small ranges reduced tiny-log allocations, but missed the large grouped memory benefit.

Tests compare snapshot bytes and complete descriptor objects, stock vs actual journal inspector reports, independent SHA of healthy journal content and ordinary append-only report prefixes, signed snapshot listing, native restore equivalence and race qualification. No external endpoints, altered journal tail, power-loss simulation or reduced proof checks. See [method](METHOD.md), [review map](REVIEW.tsv), [reproduction](REPRODUCE.md) and [the exact patch](patches/selected.stack.patch).

Qualification: 25 focused top-level tests, eight race tests, nine cumulative tests with MA24 and MA25, and the stdlib standalone build passed. Fixed-work controls retained the 71.1% grouped allocation reduction; the dense grouped timing penalty was not eliminated. For 64 grouped records that control instead cut median paired time 90% and allocation 93.3%.
