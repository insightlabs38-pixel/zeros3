# MA242 complete: reduce allocations in full paged snapshot reconstruction

**Selected ordinary DF46 overlay, not merged into engine development.** The summary path already shares a raw page buffer, but full snapshot reconstruction (including export and restore) still allocated a new block and two canonical strings per row. Combine request-owned raw scratch and one immutable key/digest string owner per leaf. Select the old storage allocation path below 1,024 rows; the header cannot reserve a large result. No decode ordering, content checks, callback ordering, or serialization change.

140 native differential reads: stock, scratch only, text owner only, both, and stock A/A, from four fixtures including the real Git tree. Each checks exact typed rows, original portable bytes and page traversal order. On missing, malformed, oversized and portable disagreement fixtures, partial descriptor and error ordering are identical. The tiny cohort showed a combined allocation-byte regression (23.7→46.6 KiB), so it stays on the old path.

| Cohort >=1,024 rows | Stock → both cumulative bytes | Stock → both allocations | Paired wall | A/A wall |
|---|---:|---:|---:|---:|
| Git | 17.24→15.71 MB | 43,483→24,290 | .887× | .922× |
| Wide | 50.04→44.92 MB | 85,977→46,639 | 1.067× | 1.166× |
| Short keys | 41.02→37.31 MB | 119,185→68,259 | .882× | .914× |

Retain for cumulative memory traffic and allocation count; no broad latency claim. Exact candidate preserves original public descriptor and portable frame, and keeps the MA239 helper shared rather than duplicating JSON logic. All 51 normal and 16 focused race tests, standalone build and vet passed; initial copy omitted repository goldens, with the failure and corrected rerun both archived.
