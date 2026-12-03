# F12: engine architecture, technical debt and implementation quality

Audited source `e8e86c5` (DF27 close; engine identical to the qualified `fcc250c`).
Full test suite NOT RUN; focused tests only. No CRITICAL or HIGH finding.

## What to act on

- **F12-001 (MEDIUM):** a DF27 optimize slice scoped to one family costs about as much as an
  unchanged whole-store pass and grows with the store (2.71 s CPU and 139 MB read at 4,096
  contents), because every out-of-scope raw chunk is re-read and recompressed to price it, every
  pass. patches/F12-001.patch memoizes verified chunk prices by content address: identical plans,
  0.32 s and 4.4 MB. The rest of the slice is still proportional to the store (DF30 plan).
- **F12-004 (MEDIUM):** the remote disk page cache keeps one open file per cached remote object,
  up to 65,504 at the default 1 GiB, and 21,000 objects exhausted a 20,000-handle limit so other
  opens in the process failed. patches/F12-004.patch caps open cache files at 256.
- **F12-002 (LOW):** Store.Close leaves the remote client's cache files and connections open;
  patches/F12-002.patch closes them (F12-004 stacks on it).
- **F12-003 (LOW):** the optimizer's reported objective differs in the last bits between identical
  runs; plans were identical in 20 runs, decision impact unconfirmed.
- **F12-005 to F12-008 (LOW):** 19,000 lines after `main` missing from the source map; about 640
  lines of unreferenced code; duplicate level-6 DEFLATE pools and helpers; 95 process-wide mutable
  settings and a remote client keyed by store path.

## Plan

DF29: the three patches, a scoped-slice cost gate, DEFLATE helper consolidation.
DF30: scope-proportional optimizer slices and a deterministic objective.
DF31: per-Store configuration and remote client, cache budget registry, generated source map,
dead-code removal. Details, duplicate dispositions and ADR applicability: REPORT.md.

## Files

- REPORT.md: interaction map, findings, duplicates, complexity, ADRs, ranked plan, coverage.
- FINDINGS.tsv: ledger. STATE.md: lease, progress and decisions taken while the owner was away.
- METHOD.md, REPRODUCE.md, raw/RECEIPTS.md: how, how to rerun, exact pins and binaries.
- code/: source inventory tool and overlay tests. patches/: candidate patches with manifest.
- raw/: compact outputs (srcmap, slice, profile, lifecycle, determinism, patch runs).

## Limits

Not a line-by-line audit: ingest, journal, locator, GC/repair, replication and HTTP paths were
inventoried, not reviewed. Synthetic text workloads up to 4,096 contents; no real remote. Machine
shared with the F11 session (CPU time and bytes read reported). Race runs passing do not prove the
absence of races.
