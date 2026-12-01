# DF20 frozen confirmation rules

Frozen before any held-out run, at the commit that adds this file. The
held-out families are `caniuse-json` and `sed-tar` (8 releases each,
`fixtures.tsv` set `holdout`), acquired twice in opposite order with equal
SHA-256. No parameter below changes after the first held-out row exists.

## Candidates

- **C1 incremental placement**: `placeAuthorityArchive` with
  `MinBenefit = 0.25` against the unchanged full placement
  (`finishAuthorityArchivePlacement`), each run of TestDF20Lifecycle.
- **C2 settle policy**: compress every epoch, optimize a family once it has
  been quiet for 2 epochs, incremental placement; compared with `deferred`
  (compress every epoch, optimize once at the end) and `eager` (optimize the
  whole store every epoch), both with incremental placement.
- **C3 multipart part reuse**: completion reuses verified part chunk digests
  (default) against `ZEROS3_INGEST_ABLATE=nopartreuse`, same binary.

Lifecycle runs: stagger 4, settle 2, keep 2, GOMAXPROCS 2 on a pinned pair.

## Rules (all must hold)

1. **Correctness, every run**: TestDF20Lifecycle PASS (deep verify after the
   final maintenance, every retained version reads back as acknowledged
   content); C3 runs read every key back exactly.
2. **C1 writes**: lifecycle physical write bytes (write_bytes minus
   cancelled), incremental / full: ≤ 0.90 under `scoped` and ≤ 1.00 under
   `settle`.
3. **C1 storage**: final allocation incremental / full ≤ 1.02 and mean
   allocation over epochs ≤ 1.05, both policies.
4. **C1 CPU**: total process CPU incremental / full ≤ 1.05, both policies.
5. **C2 cost**: settle optimizer + placement CPU ≤ 1.30 × deferred's, and
   ≤ 0.50 × eager's.
6. **C2 storage**: settle mean allocation over epochs ≤ 0.85 × deferred's;
   settle final allocation ≤ 1.10 × eager's.
7. **C3**: medium multipart (8 MiB parts, 1 and 4 clients, 3 interleaved
   reps): median CPU per MiB reuse / no-reuse ≤ 1.00 at both client counts,
   and median throughput ratio ≥ 0.97.
8. **Recovery**: an `eager` incremental run interrupted after 3,000 ms of
   epoch 6's background work restarts, deep-verifies, and passes rule 1.

A rule that fails is reported as failed; the candidate's status follows.
