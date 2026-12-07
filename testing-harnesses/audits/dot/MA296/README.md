# MA296: reduce remote list rows within a guarded scan

**EFFECTIVE for retained list memory.** Callers that count inventory rows or want only a subset can accumulate scratch state after each fully accepted page, rather than retain every row until enumeration ends. The initialization and backup-list callers publish only a successful complete count. Orphan collection stages only syntactically valid, currently unregistered candidates; it checks their age and can delete only after the final page succeeds. No deletion, persistent count or registry update is authorized by one page alone.

| Signed loopback, 512 entries/page, one ignored row per page | Allocated heap old → new | Retained heap old → new | Wall / A/A |
|---|---:|---:|---:|
| 4 pages | 4.60 → 4.26 MB | .174 → .027 MB | 1.179× / 1.046× |
| 36 pages | 41.80 → 37.82 MB | 1.42 → .008 MB | .985× / 1.041× |
| 120 pages | 142.52 → 125.14 MB | 5.21 → .073 MB | .948× / 1.038× |

Retained heap is after GC with the list still usable in the stock path; the visitor returns only the count and sum. Small residuals include loopback transport GC noise. The callback path was not reliably faster on small scans; identical signed page count and row/size totals hold for every arm. A failure on a later page records zero deletes even when the first page has a valid old unregistered root, and a successful dry run on that same fixture finds one candidate. Existing managed collection tests pass as well. [Reproduction](REPRODUCE.md).
