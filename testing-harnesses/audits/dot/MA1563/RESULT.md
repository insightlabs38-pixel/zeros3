# MA1563: native metadata pressure with 55 distinct remote stubs

Refines [MA1562](../MA1562/RESULT.md), which retained just one
oversized index. Ingest the same four actual release bodies at an
explicit smaller pack target, then move/offload normally. Verified
55 distinct local read indexes with 81,808 total wire bytes.
Configured metadata and page caps sum to 512 KiB in each arm.
Read-index load attempts are counted separately from payload GETs.
No policy or format change. All 1,920 signed responses exact.

| Warm per 80 reads | Index cap | Index loads | GETs | Payload bytes |
|---|---:|---:|---:|---:|
| Cyclic | 8 KiB | 82 | 85 | 2,506,752 |
| Cyclic | 32 KiB | 70 | 85 | 2,506,752 |
| Cyclic | 128 KiB | 0 | 85 | 2,523,136 |
| Skewed | 8 KiB | 77 | 81 | 2,260,992 |
| Skewed | 32 KiB | 29 | 81 | 2,260,992 |
| Skewed | 128 KiB | 0 | 82 | 2,293,760 |

Both pairs reproduced those counts and bytes. Large metadata
share spent 0.7–1.4% more network bytes to avoid all warm local
index loads. Its warm wall time improved 6–18% in cyclic pairs but
worsened 9–18% in the skewed pairs. The 32 KiB arm removed
48 out of 77 skewed reloads without changing the wire trace,
but does not eliminate cyclic churn.

**Keep the existing production split.** These are constrained
loopback configured budgets and wire charges, not retained RSS or
production link measurements. A useful follow-up needs operators'
relative remote I/O and local parse costs, not just miss counts.
