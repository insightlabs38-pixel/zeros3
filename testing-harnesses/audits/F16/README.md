# F16: alternative storage-engine architectures

**Verdict: LIMITED.** Source pin 89cf2f4 (DF29 close); audit branch `audit/df-f7-f14`, this directory only.
No writes to research/next or main; the engine source is unchanged (build-tagged test files only). Root test
suite NOT RUN (not applicable: no engine patch).

## What the bytes say
For collections of small objects the engine's per-version architecture, not its codec, is the largest
remaining cost: a manifest object, two framed pack records and a raw JSON journal record cost ~850 B per
object (32-48% of the store; F16-001). A working prototype that keeps one authenticated row per version in a
sorted keyspace (OT-1: WAL, immutable runs with inline small bodies, CDC blob files for large objects,
manifest/CURRENT publication, exact reclaim) stores the *same payload bytes* with 65-124 B of metadata.

- **Frozen holdout (C1-C5, HOLDOUT.md):** H-npm (15,360 files) 12,877,824 B vs engine cold tier 26,054,656
  (-50.6%; -45.7% vs the binary lane's cold store) at GET p50 15.2 vs 16.3 us; hot DEFLATE -41.6% at identical
  payload; with OT-1's own history kept as well (post-holdout run) still -47.0%. Supplementary H-json2 -24.9%. H-json turned out to be one 15.8 MB bundle and fails C1/C2 (-7.4%,
  -2.3%), as large objects should (C3 PASS on H-ver: -2.6%). Every GET matched its SHA-256; every store verified.
- **Scale (10^6 synthetic ~1 KB objects):** 719.9 MB vs 1,672 MB at byte-identical DEFLATE payload (70 vs 1,023 B
  per object beyond payload); open 6.5 vs 476 ms; heap 4.9 vs 68 B/object; GET p50 18.5 vs 25.3 us; PUT 228 vs
  403 s; LIST 1.15 vs 0.31 s (OT-1 slower). At 200K: 83-153 MB vs 299 MB (95.6 MB with history kept).
- **Churn:** after overwrite/delete/prune the engine keeps 35.4 MB, half of it raw journal (F16-004); OT-1
  keeps 10.8 MB with a compressed body-free history (8.9 MB without): 55-70 B per mutation instead of 369-524 B.
- **Refuted:** key-ordered value blocks (11-17% more bytes, GET 4.4-35x; C4 FAIL); a SQLite table as
  substrate (258-970 B/object overhead; 3.2 GB of device writes for 200K PUTs vs 1.2 GB). **Neutral:** large, versioned, random objects (+-3%); the engine's
  delta lane stays far ahead on versions (H-ver cold 307 KB vs OT-1 664 KB, raw/hver/). **Held:** WAL-first writes (0.51x device bytes with one writer,
  0.70x with 16; equal wall time).
- **Post-holdout (not holdout-confirmed):** OT-1b direct records drop per-object index entries: a further
  -1.4 to -4.6% on dev and holdout families, -9.8% at 200K, and 5-46 B/object heap at unchanged GET (raw/post/).

**Correction.** The adaptive start missed the engine's paged namespace (B3 generations): its 200K heap figure
(352 B/object) measured an overlay below the 2^18-row paging floor. F16-003 is retracted and the "namespace as a
sorted run" proposal withdrawn (RECONCILIATION.md); what remains is open-time journal hashing (F16-010).

No CRITICAL or HIGH finding; no engine defect found. Recommendation: a staged program inside the engine
(journal-carried locators for single-chunk objects, sealed and digested journal segments, then namespace
generation rows that carry locators and small bodies) before any new store format (DECISIONS.md section 6).

## Files
| file | content |
|---|---|
| DECISIONS.md | answer, cost map, ranking, decision table, maturity matrix, staged program, F17/F18 handoffs |
| ARCHITECTURES.md | authority graph, OT-1 format/publication/recovery spec, guarantees, screened alternatives |
| FINDINGS.tsv / .jsonl | F16-001 ... F16-010 (F16-003 retracted) |
| IDEAS.md | F16-I001 ... F16-I021 |
| RECONCILIATION.md, HOLDOUT.md | baselines, prior work, hypotheses H1-H7; frozen holdout with deviation D1 |
| METHOD.md, REPRODUCE.md | stages completed, fairness rules, host; commands for every receipt |
| code/, raw/ | prototype (`zeros3_f16_ot_test.go`, tag `f16ot`), tests, harnesses, controls; receipts |

## Why LIMITED
Substrate-level timings only (no signed HTTP path); process cuts, not power loss; OT-1 lacks multipart, auth,
delta, incremental compaction and remote placement; the compatible engine step is modeled, not built; remote-
first and other alternatives screened only; synthetic data at 10^6; single samples on a shared 4-vCPU host.
