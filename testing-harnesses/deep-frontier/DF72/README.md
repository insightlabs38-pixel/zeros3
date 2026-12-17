# DF72 · Pack-maintenance selection and deferred compression

**Baseline:** `research/next` 08fcb4bc (DF69_DF70_INTEGRATED; engine `zeros3.go` sha256 e23656a2…). **Final engine:** sha256 237e85ef…
No persistent format, codec, chunk identity, manifest or publication change. This changes selection and accounting plus one rotation trigger.

## Gap (reproduced on the baseline)
Ingest writes raw: segments are sealed by renaming them, and direct packs (≥256 KiB) are raw; the engine comment says "repack compresses later". But no ordinary path ever compresses a fully live raw pack:
- online passes pick only reclaimable packs;
- `repack -apply` does the same;
- `-recompress` rewrites everything unconditionally (it rewrote the 58 MB random store to save 0.65 MB);
- opt-in `RecompressRaw` needed a byte budget and admitted a pack if any of its first 3 records saved 1/16 (DF61 D61-R, FB-05).

## Changes (zeros3.go, maintenance/repack)
- **Candidates are fully raw live packs only** (`CompressedRecs == 0`). DF47 invariant: a raw record in a pack whose writer coded something was already tried and is incompressible, so coded packs are never sampled. That makes this a stateless "already tried" marker; it needs no format change.
- **Screen (`rawSampler`):** stratified random sampling, 16 strata seeded per pack, ≤128 KiB read per pack. It averages the per-record DEFLATE saving (the 1/16 rule applies). Expected gain = dead bytes + saving × live bytes; admit if gain ≥ 1/4 of the pack (`archiveMinBenefit`).
  - The first version used plain systematic sampling and aliased with a periodic layout: every sample hit a manifest record. Fixed; error over 52 packs is now mean 0.044, max 0.20 (raw/estimate.jsonl).
- **Online (`maintSelectPacks`, `maintScreenRaw`):** default passes now screen raw packs (`RecompressRaw: true`; serve flag `-maintenance-recompress-raw` now defaults to true).
  - Sampling budget is 4 MiB per pass; the decline cache holds current candidates only.
  - Ranking is by expected benefit density inside the existing byte/count caps (8 packs, 50%, free-space floor). Over-budget candidates are deferred, and DF37 continuation passes pick them up.
- **Quiet-segment rotation (`maintRotateQuiet`):** an active segment ≥ 8 MiB that is unchanged since the previous idle pass is rotated, so it becomes eligible.
- **Offline:** `repack -raw-min-benefit` (default 0.25, 0 = off) applies the same screen. `-recompress` is unchanged. The `-maintenance` default stays `off` (owner-gated).
- **Accounting:** `RepackResult.raw_candidate_packs` and `raw_selected_packs`; `MaintReport.rotated_bytes`; `PacksDeferred` covers budget misses.

## Evidence (same host, interleaved, cold page cache per pass; medians; raw/pass-summary.txt)
Default online passes until quiet, baseline → candidate (reference = baseline with unlimited `RecompressRaw`):

| store | MB | passes | CPU s / wall s | vs reference |
|---|---|---|---|---|
| src (GOROOT .go) | 95.16 → 24.42 | 1 | 2.35 / 1.07 | same bytes, same CPU |
| vers (4 versions, 30% deleted) | 130.9 → 29.46 | 2 | 2.95 / 1.35 | 29.40 |
| mixed (src+random, interleaved) | 130.3 → 59.16 | 1 | 3.16 / 1.43 | same |
| big (2 MiB direct packs) | 50.4 → 9.35 | 3 (8-pack cap) | 0.91 / 0.43 | same |
| rand (control) | 58.14 → 58.14, 0 rewrites | 0 | 0.10 | reference rewrote 57 MB for 0.65 MB |

- Peak heap is 33–46 MiB (reference 30–46). Sampling reads 1.5–5.5 MB once.
- After a reopen: 0 sampling on compressed stores; 0.28 MB on rand (the decline cache is not persistent).
- Steady-state no-op pass device reads drop (src 56.7 → 22.6 MB) because the packs are smaller.
- **Offline `repack -apply`** (raw/cli.jsonl): src 95.8 → 25.1 MB in 0.94 s; vers 132 → 30.6 MB; mixed 131 → 60.1 MB; big 50.4 → 9.35 MB; rand untouched (0.28 MB sampled). `verify` passes on all of them.
- **Price, reads** (raw/reads-summary.txt; warm, in-process):
  - small GET p50 6.5 → 17 µs, whole-store CPU ×1.7;
  - 2 MiB GET p50 3.7 → 6.1 ms;
  - 4 KiB range p50 174 → 315 µs.
- **Price, foreground during a ~1.1 s pass** (raw/fg.jsonl): GET p50/p99 unchanged (5.9/123 µs vs idle 6.2/115); PUT p99 1.6 → 5.7–8.6 ms (shared-device fsync, the same as the reference pass).
- **Price, churn** (raw/churn.jsonl; 16 epochs of 50% overwrite + prune): mean footprint 101 → 45 MB and final 107 → 51 MB, for 12.4 vs 4.1 s CPU and 158 vs 46 MB rewritten. That is about 0.15 s CPU per MB saved.

## Qualification (final binary unless noted)
- New `zeros3_df72_test.go`:
  - default pass compresses raw packs; incompressible packs are sampled once; coded packs are not sampled;
  - opt-out and budgets; quiet rotation; repack `-raw-min-benefit`; mixture screen boundaries;
  - compress while serving (concurrent GET/PUT); crash cuts at 9 hook points in a subprocess, each reopened and verified;
  - near-full disk on a 40 MiB ext4 loop (`ZEROS3_DF26_FULL`).
- Focused families (Maint, Repack, GC, Compact, FB03/05, B4, G1, DF20/26/27/31–39/45–49/52–56/61/64/67/72, P3, P1C, Seg/Seal, Tier, Rotat, Recompress, Raw): 468 run, 422 pass, 46 env-gated skip, 0 fail (raw/focus2.txt). `-race` on DF72/B4/G1/FB05/FB03 sinks/DF20/DF37/Maint: PASS (raw/race*.txt).
- Every test that invokes the `repack` command line (authority, B9, DF52, G1, P3, P4, rep): 15 pass / 3 env skip. The baseline arm's 3 failures are old-binary tests that need `git show` and do not run in an archive tree (raw/cli-tests-*.txt).
- validate.sh lanes tier, locality, direct-pack-life, history-life and tier-life: PASS. The last two needed the two baseline commits fetched first (raw/lanes.txt).
- gofmt, vet, toc_check, and static `CGO_ENABLED=0` linux/amd64+arm64 builds (raw/static.txt). Trial merge with research/df71 90155a3c (not pushed): raw/merge-trial.txt.
- **DF64 prior failures, same-batch interleaved base/candidate** (raw/flake.tsv):
  - TestB4InFlightPutAcrossPass: 40/40 and 40/40 pass.
  - TestFB03_ConcurrentSinksLinearizable: 40/40 and 40/40 pass.
  - Q60-1 at GOGC=5: base 3/6, candidate 4/6 heap faults with the same signature. Its options take no DF72 path (RawMinBenefit 0, no raw screen). Pre-existing; not repaired.
- Changed existing test: TestDF20RepackMinBenefit now asserts that the coded pack is skipped *unsampled* (the decision itself is unchanged).
- skip-policy.tsv: added TestDF65Phases (F27) and the DF72 env-gated harness entries.
- Not run (per protocol): root-qualify, authority, authority-race. Authority and durability semantics are unchanged.

## Book (Bakhvalov)
- §2.1/2.4 noise: cold cache per pass, interleaved arms, repeated rounds; no PMU.
- §13.2 contention: the PUT p99 rise is fsync sharing, bounded by the pass caps.
- §8/9: none needed. Pass CPU equals the reference; the screen cost is ≤128 KiB per pack.

## Reproduce
`code/panel.sh WORKDIR [stores|pass|fg|churn|cli|flake|all]` builds the baseline (08fcb4bc engine + harness) and candidate binaries, the five stores, and interleaved runs into `WORKDIR/raw/`. `code/aggregate.py raw/pass.jsonl` writes the table. Estimates: `ZEROS3_DF72_STORE=dir go test -run TestDF72Estimate`.
