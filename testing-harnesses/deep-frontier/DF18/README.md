# DF18 · Global dedup index scale

**Verdict: RESEARCH, with the limiting resource identified.** At tens of
millions of chunks, the native locator is limited by resident memory and by
the transient copies its merges make. Lookup CPU is not the limit. A
fingerprint-run prototype with disk rows and 5 B/record resident memory
removes that limit. It stays exact, and it costs one row read per positive
lookup. It remains a test-only prototype, and engine defaults are unchanged.

## Native scale curve (sealed native packs; one process per population)

| Records | 1.06M | 4.24M | 16.9M | 33.9M |
| --- | ---: | ---: | ---: | ---: |
| Resident B/record (RSS) | 54.4 | 55.2 | 55.6 | 55.8 |
| Cold open s (CPU s) | 0.25 (0.48) | 1.06 (2.1) | 4.35 (9.1) | 9.69 (19.2) |
| Warm lookup p50 pos / absent / near-miss ns | 511/57/509 | 699/166/715 | 812/205/778 | 873/226/1033 |
| Ingest copy amplification | 7.9 | 18.9 | 28.3 | 36.3 |
| Ingest peak heap / live after | 229/87 MB | 1.16/0.35 GB | 5.16/1.42 GB | **8.32/2.40 GB** |
| Publish p99 / max ms | 25/25 | 28/28 | 134/193 | **336/611** |
| Purge 30% of packs: s, peak heap | 0.25, 0.18 GB | 0.52, 0.76 GB | 2.7, 3.1 GB | 5.7, 5.6 GB |

Resident cost is flat at 54.5 B/record. A linear model fitted on 1M and
4M predicts 16M and 32M within 1.8% for RSS and −1.2%/−11% for cold open
(`raw/summary.tsv`). Extrapolated, 100M chunks need 5.5 GB resident and
~26 s to open, with merge peaks near 19 GB. At 1B, the resident set alone is
55 GB. Copy amplification grows as the level ratio (∝N^⅓). During merges,
peak heap reaches 2.6–3.6× live, so a 37M-record store reached VmHWM
9.7 GB. Inside a 1 GiB memory cgroup, the canonical open of that store was
OOM-killed. Lookups stayed below 1.1 µs, and readers never lost an
acknowledged record during ingest, merge or purge.

## Candidate: fingerprint runs vs native and DF14 ordinals at 33.9M

| | Canonical | DF14 ordinals | Fingerprint runs |
| --- | ---: | ---: | ---: |
| Resident B/record | 54.5 | 3.5 | 5.0 |
| Cold open | 9.69 s | 13.3 s | 0.53 s (169 MB read) |
| Build (from packs) / bytes written | (open) | 34.9 s / 3.7 GB | 33.6 s / 6.2 GB |
| Cached positive p50 | 0.87 µs | — | 1.44 µs (repeat panel) |
| Uncached positive p50 | — | 165 µs | 76–89 µs |
| Absent p50 (no I/O) | 0.23 µs | 0.42 µs | 0.45 µs (1 run), 0.95 µs (5 runs) |
| Ingest +4.2M: peak heap | 8.32 GB | rebuild only | 0.70 GB |
| Ingest publish p99 / max | 336 / 611 ms | — | 25 / 43 ms |
| Probe per ingest chunk | 0.38 µs | — | 2.1 µs |
| Online update | in-memory levels | monolithic rebuild | tiered runs, disk WA 3.3× |

Under a 1 GiB cgroup, runs served the 38M-record store with a cached
positive p50 of 1.49 µs. Under 384 MiB, with the 2.1 GB of rows mostly
uncached, positives took about 80 µs and absences stayed near 1 µs. Every
panel's exact-read samples passed. Recorded costs include reader tail stalls
during run merges (max 140–189 ms, versus 41–50 ms canonical) and slower
open growth than linear (the model underpredicted 32M by 45%).

## Admission scope (authentic, 602 MB, 94 pinned objects)

Every duplicate byte came from the same object, the previous version of
the same key, or the last 16 uploads (0.05% needed more than four). This held for native CDC
(126 KiB mean) and an 8 KiB-target cut (18 KiB mean), forward, reversed
and interleaved, including the held-out GNU grep family. Zero bytes would
have been found only by a global search. With the fine cut, the previous
version supplied 88.7–100% of duplicates and the same object supplied the
rest. Chunking plus SHA-256 cost 32–182 µs per chunk, so a resident global
probe (0.2–1 µs) costs under 3%. Restricting the search therefore saves
nothing measurable while the fingerprints are resident. Previous-version
locations are the useful hint for positives on disk-resident rows. These
histories do not test cross-key duplication.

## Correctness and qualification

Exact equivalence with the native locator held for every member, absent
digest and near-miss. The run-prototype tests also passed for readers
during merge and swap, a crash before publish, a damaged row (fails
closed), a damaged resident section (falls back to pack indexes), a stale
run after pack removal, purge, and 512 digests sharing 64 prefix bits. The
purge test found and fixed a prototype bug: a run claimed packs it had
dropped. Race runs covered DF18, FB03 locator, locator, tier and DF14
ordinal tests. The single-file build and go vet passed. The full suite
(1,794 top-level passes) failed only on the six tests that DF17 recorded as
baseline failures. It also failed once on TestB9ExeRepresentation, which
passed in isolation on both DF18 and the baseline
(`raw/qualification-full-summary.txt`).

## Next architecture

Persist the large locator levels as fingerprint runs. Keep the small
newest levels in memory as the hot partition, and keep native pack indexes
as the recovery source. Run lifetime should follow snapshot epochs. Merges
must stream so they never double the resident set. Cached positives need
batching or row caching to reach native speed.

[Method](METHOD.md) · [Reproduce](REPRODUCE.md) · [Workload](workload.json) · [Raw](raw/)
