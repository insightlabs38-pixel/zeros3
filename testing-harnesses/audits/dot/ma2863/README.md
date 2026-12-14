# MA2863 — Full reopen retains a conservative dense gate

Applied the same scoped candidate to the same 4,096 immutable files,
using native persisted manifest coverage from zero to full.
Exact pack bytes, 420 signed 4 KiB responses, and deep verification
matched. Two independent dense experiments both improved the median.

| Covered packs | CPU vs stock | Wall vs stock | Allocation vs stock |
|---:|---:|---:|---:|
| 4,096 | 0.870× | 0.884× | 0.890× |
| 3,072 | 0.961× | 0.957× | 0.932× |
| 2,048 | 1.003× | 0.999× | 0.931× |
| 128 | 1.004× | 0.999× | 0.979× |
| 0 | 1.000× | 0.991× | 1.000× |

The 75%-coverage wall improvement was small; CPU improved in only
four of seven pairs. Keep the initial profitability gate at a run
descriptor count at least as large as the inventory. This is a cheap
screen, not a coverage assertion: all records and pack identity
remain validated.
