# DF54 · Integrated system economics and the competitive frontier

**Verdict: DF54_PARTIAL.** Phase A measured the DF53 engine as a continuously serving system, which earlier batches had not done. Its largest practical loss was steady-state online maintenance: about 50 CPU-s per release epoch for about 45 MB of new content, 4x the one-shot cost per MB.
One cause was a plan-cache lifecycle defect. DF54 fixes it natively (D54-D2/D3), and a fresh frozen holdout confirms the fix: maintenance CPU **0.423x**, identical authoritative bytes, peak RSS 0.881x.
It is PARTIAL because the remaining steady-state cost (option trials, 45% of server CPU), the 4x RSS gap to RustFS and the post-maintenance read tail are measured but not reduced, and remote/WAN lanes were not exercised.
Engine `zeros3.go` `dd7524ab…` (= frozen candidate `8380f482…` plus source-map line numbers); DF53 `2be3f56d…`.
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) ·
[Reproduce](REPRODUCE.md) · [Handoff (DF45-54)](HANDOFF.md)

## Phase A: where the integrated engine stands (raw/phaseA; one host, loopback, not a real provider)
| lane | ZeroS3 (DF53 engine) | RustFS 1.0.6 | restic 0.17.3 |
|---|---|---|---|
| DF28 lane 346 MB: stored | 71.8 MB auth + 37.3 MB plan cache | 347.9 MB | 110.4 MB (backup only) |
| one-shot optimize | 43.7 s wall / 105.6 CPU-s (DF28: 141 / 393) | none | 4.0 CPU-s backup |
| whole GET p50/p99 | 1.27/16.4 -> 1.14/71.7 ms after maintenance | 1.38/25.3 ms | restore 1.1 s (all) |
| 14-epoch lifecycle, retention 3 (dev) | 105.8 MB total (97.3 auth), 241 CPU-s maintenance, RSS 798 MB | 170.3 MB, no maintenance, RSS 181 MB | n/a |
- ZeroS3 has no AWS Versioning API, so its history is not readable over S3. RustFS's noncurrent GETs (p99 20-30 ms) have no ZeroS3 counterpart. Encryption and durability settings differ between the systems (METHOD.md).
- Attribution of the online epoch: every epoch's first slice missed the plan cache for every node (feature hits 0 of ~400). Option trials were 68% of CPU (MatchLocal 26%, DEFLATE envelope pricing 24%).

## Mechanisms (DESIGN.md; no format, retention, deletion, authority or read change)
- **D54-D2**: a converged family-scoped slice (DF27 `pol.scopes`) was treated as a complete pass. It therefore evicted
  every other family's live plan-cache entries. Scoped slices are now never complete (zeros3.go `g.pc.finish`).
- **D54-D3**: a maintenance pass that removed manifests or authority bodies makes the whole store due. That slice is
  a complete pass, so the entries of removed contents are evicted promptly instead of lingering up to the 256 MiB
  budget. `optimize.sweeps` in the maintenance status.

## Confirmation h54 (FROZEN.md committed d49e4938 before the fetch; raw/h54/rules.txt): R1-R7 PASS
| rule | result |
|---|---|
| R1 exact reads, verify -deep, retained versions | PASS (3 per key, both arms) |
| R2 authoritative bytes (+-1% final, +-3% per epoch) | 1.0000 final, 1.0000-1.0001 per epoch |
| R3 maintenance CPU over 14 epochs (<= 0.90) | **0.423** (32.7 vs 77.4 CPU-s; reps 33.4/32.1 vs 70.3/84.5) |
| R4 peak RSS (<= 1.05) | 0.881 (369 vs 419 MiB) |
| R5 total bytes incl. cache (byte-time <= 1.10) | 1.055; final 72.9 vs 69.2 MB |
| R6 current GET p99 (median ratio <= 1.15) | 1.065 |
| R7 cold restart first GET | 56 vs 56 ms |
On the matched development lane (DF20, retention 3, raw/dev/dev14-*), maintenance CPU is 173 vs 241 CPU-s (0.72x) and maintenance writes are 111 vs 220 MB. Authoritative bytes are identical (97.3 MB). The total is +8.5 MB of retained plan cache.

## Negative results
- D54-D1 overlapping the whole-read digest with decoding: 5-8% on the worst objects, so it was not adopted. The read tail comes from depth-2 reverse chains.
- H54-1 unbounded/warm online slices: no CPU gain, and peak RSS rose to 1.27 GB.

## Correctness and qualification (LEDGER)
- `TestDF54ScopedSliceKeepsOtherFamilies` fails on DF53 (26 entries evicted). `TestDF54SweepAfterRemoval` covers
  sweep, settle, and no sweep without removal. Mutants: 4/4 killed. Focused DF24/27/28/37/41/45/49/50 families PASS.
- Final engine dd7524ab (production binary b48d0d1d, test binary 0a5be05c): fast PASS. Strict root-qualify PASS:
  2322 = 2074 pass + 248 policy skip (+2 DF54, none removed, no status change; costs and baseline refreshed).
  Authority PASS: hook 1965 + 237, native 109 + 11, G1 ledger exit 0 (316 tests, 36 invariants).
  This took one exact `prior-failure` acknowledgement: `TestB4InFlightPutAcrossPass`, the known hook timing flake (DF41/DF44).
  Under the hook with load it fails 3/60 on DF53 and 4/60 on DF54, with the same signature (raw/flakes).
- Authority attempt 1 (an earlier test binary) failed in the hook lane, and its evidence is kept. Fixed: my test's premise. Under
  retire-all, the first pass collects replaced bodies, which is a removal. Two known flakes also occurred: FB03, which fails 5/20 on DF53
  and 8/20 on DF54 under the hook and 0/20 in normal mode, and FB10, 0/20 isolated on both.
- Targeted race (t1run -mode race, families TestDF54/27/28/37/41/45/49/50/B4, 30m per test): 73 selected, 68 pass + 5
  skip, 0 failing, 0 DATA RACE. Static PASS: gofmt, vet, stdlib only, no new imports, reproducible build, source maps,
  identity (11 commits), 0 trailers (raw/static.txt).
- NOT RUN: fuzz (no parser/format), SIGKILL/ENOSPC (no durable change), WAN/shaped link and remote backup churn,
  MinIO (unavailable), borg/zstd CLI, real provider, power loss, multi-hour lab.
