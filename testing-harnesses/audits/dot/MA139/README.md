# MA139: stop retaining decoded bytes after staging compression

**EFFECTIVE for staged live heap; choose logical-length-only.** Applied against MA137 preferred SHA-256 `9bca9fdc6a23cc945863bee0b6d84d4251ff7c7c4483487ff489ac3cad505927` from closed DF44 `f59a37a6a703ecfe893fb522540d822336de658b`. The patched source is `8bb5f6ce63dfe293ef13cd05474c2cf1597a2c2ebc1a0658856372c10b4bef1f`.

The prepared-row struct retained both the original logical bytes and the independently cloned encoded payload. Ordered append only needs the payload and original length. The selected patch stops retaining the redundant slice, including the bytes from failed reads; it still charges the exact previous logical length. Raw rows retain their single required payload. This preserves codec decisions, byte order, SHA, budget handling and durability.

| First prepared window after forced GC | MA137 live heap increase | Logical-length only |
|---|---:|---:|
| Compressible, 64 × 64 KiB | 6.412 MB | 2.217 MB |
| SQLite amalgamation, 64 × 64 KiB | 7.642 MB | 3.447 MB |
| Mixed raw/compressed | 6.384 MB | 4.286 MB |
| Forced raw | 4.201 MB | 4.200 MB |

All five workload packs and all three later corpus receipts matched IDs, record counts, byte charges, and reopened logical bytes. Total allocations did not materially fall on wide inputs; this removes unnecessary retention, not decoded-byte production. The quiet confirmation six paired samples per asset gave ordinary-GC median wall ratios .951× (SQLite), .902× (all-raw Parquet), and 1.090× (Go binary); GC-disabled results .968×, .989×, and .934×. Some wall measurements were severely noisy in both directions; no CPU-speed result is selected. A first acquisition had a 1.226× SQLite median paired wall estimate that did not reproduce.

The separate two-array/mailbox variant reduced allocations for 1,537 small raw records by 111 KB (~8.8%), but had mixed speed results and did not reduce large-record live heap independently. Both changes together reproduced the heap win but added lifecycle complexity and had no consistent timing advantage over the minimal patch. Keep the alternatives for a stage dominated by many small records; leave them out of the preferred series.

**Qualification:** 240 native grid cells, 108 authentic confirmation cells, explicit partial-read/cancellation/budget/drain checks, native pipelined-repack crash and exact ordinary packs, and race checks. See QUALIFICATION.md. No file format change, full suite, external storage test or peak-RSS claim.
