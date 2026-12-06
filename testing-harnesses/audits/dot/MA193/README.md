# MA193: Stream the raw pack ledger against already-owned rows
**Selected.** Read and compare canonical metadata and the exact raw
pack payload proof on one opened file. The index reader no longer
constructs a second full array of entries. Its duplicate table stores
ordinals into writer rows that have already compared equal; ties still
require the full 256-bit digest. A 32-probe bound and a size cap send
unusual cases to the same full validator without reopening the file.

| Native P2, warm local read-back | Alloc MiB base → selected | Median range, ms |
|---|---:|---:|
| Raw exact proof, 128 rows | 0.546 → 0.530 | 0.11–0.14 → 0.09–0.10 |
| Raw exact proof, 4,096 rows | 1.82 → 1.35 | 1.94–2.57 → 1.48–1.70 |
| Raw exact proof, 32,768 rows | 5.59 → 1.83 | 12.4–13.8 → 10.9–11.4 |
| Raw exact proof, 50,000 rows | 6.51 → 2.33 | 19.9–22.2 → 18.0–18.6 |
| Full segment seal, 32,768 rows | 7.19 → 3.44 | 16.3–17.5 → 13.1–13.5 |

Two rotated labels per build. Physical pack digests matched in every
cell; rows are synthetic 512-byte raw payloads. This is a local
post-write proof measurement, not service p99, storage size or RSS.
One opened descriptor alone did not move allocation. Keeping a normal
digest map but dropping the copied rows saved 1.75 MiB at 32K. The
compact table saved another 2.0 MiB. A too-dense first preview fell
back frequently at 50K and allocated **more** than baseline. The
selected table stays below one-third occupancy and keeps probes bounded.

Returned pack metadata, the mismatched-row fallback and erroneous
expected digest checks agree with the original proof. Native race,
standalone build and vet receipts are retained. No proof, payload, format
or publication barrier was removed. See [reproduction](REPRODUCE.md).
