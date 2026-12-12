# LR567 | Restart-block choice holds across ELF and SQLite, with different storage budgets

Same native CDC and repack pipeline as [LR566](../LR566/), no type-specific representation. ELF is the shipped gofmt tool named and hashed in the receipts. SQLite is a separate deterministic valid 4 KiB-page fixture produced by make-sqlite.py. Stock reader, warmed file system with the store chunk cache disabled and cleared between signed ranges. All 540 signed bodies matched and each pack verified.

| Workload and block choice | Change in allocated pack space | Change in local bytes for 4 KiB reads | File calls, 18 reads |
|---|---:|---:|---:|
| ELF, 16 KiB | +4.9% | −77.7% | 36 → 54 |
| SQLite, 16 KiB | +7.6% | −80.0% | 36 → 54 |
| SQLite, 32 KiB | +5.2% | −74.6% | 36 → 54 |

Under the same 7% pack-space budget as LR566, prefer 16 KiB for this ELF but 32 KiB for this SQLite fixture. 512 KiB requests had a much smaller byte benefit and generally twice the calls. A size chosen for sparse access is not a default for whole or broad reads. This study measures allocated pack space and file-returned bytes, not drive traffic or latency.
