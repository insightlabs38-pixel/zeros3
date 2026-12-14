# DF94 · Similarity discovery and matching execution

**Baseline:** research/next 619728c8 (engine = tested integration tree 7c9f1412). Host: 4 vCPU Xeon 2.3 GHz, 15 GiB,
Go 1.27.0. Families: DF53 dev (25 objects), held-out holdout (339) and holdout2 (65); DF84 kubectl history (kub,
49 MiB ×6) and the generated blk48 stress image. Lab code in code/ (build tags `df94lab`, `df94mlab`, `df94cap`).

## Cost map (raw/profile-baseline-dev.txt, cold dev pass, 19.7 CPU-s)
- MatchLocal 30% (bestNear 23%), index build 17% + memclr 5%, trial encode (xdEncodeFramed) 20%, solver touch 10%.
- Per locality (raw/ml-dev-perloc.txt, 1733 captured calls): loc 256 is 3.4 of ~6 match-s. 34 M candidate checks
  there re-verify far matches that loc>0 then rejects, and the same diagonal is re-extended position after position.

## Literature (code/literature.md)
Finesse, Odess, Argus and Sonic pick one resemblant base per chunk. ZeroS3's selection features cost 2% of the pass,
so their speed-ups don't apply here. Ddelta's sampled anchors match the lab's s/i variants. Sonic's lesson was kept:
judge on final stored bytes, not candidate recall. No parameters were copied.

## Sampled probing (raw/mlab-dev-sweep1.txt, ml-dev-*.txt)
Captured MatchLocal calls (code/capture.diff), replayed per variant. Best-envelope bytes vs the full-matcher oracle:

| variant | bytes vs oracle | match time |
|---|---|---|
| content-sampled 1/2 (s1/i1) | +0.77% | −32% |
| content-sampled 1/4, 1/8 | +2.0%, +4.5% | |
| fewer slots k2..k6 | +1.38..+0.37% | |
| base-side positional b2..b4 | +2.3..+4.3% | |
| target positional stride p2, p3, p4 (all localities) | +0.13%, +0.24%, +0.63% | p2: −30..35% |

Base-side sampling hides diagonals, so the greedy parse takes worse matches. At loc 0 even p2 costs +0.22%; the exact
tricks there (prefetch, memo) give only ~7%. So loc 0 stays exact.

At loc>0 a match is accepted only if it is at least `loc` bytes long. So a stride below loc/8 still lands inside every
accepted match, and the same match is found:
- loc 32, p4: −0.007% envelope, match −44%.
- loc 256, p8: +0.013% envelope, match −70%.

## Adopted
1. **C2: locality-aware probe stride plus exact diagonal memo** (MatchLocal and the windowed matchWindow).
   - Stride is `clamp(loc/8, 1, 8)`. loc 0 is unchanged.
   - An 8-entry per-call ring remembers verified diagonals (forward/backward extents). It is reset after each emitted
     copy, because backward extents are bounded by the previous start.
   - The memo is exact: tests compare against a reference matcher, and two mutants of the reset are killed.
2. **C4: windowed index build.** Scan workers now mix the anchor hashes. Inserts go in 64-anchor prefetched batches,
   still in chunk order, so the table is bit-identical.
   - Overlapping the insert with the scan was faster alone (wall −50%) but cost 6% more CPU in the kub pass, because
     it contends with the scan and with concurrent encodes. Rejected.
3. **F31 plan-source cap.** The planning-source budget is capped at GOMEMLIMIT/8, floor rgPlanSrcCacheMin/2.
   - The outcome is identical with and without the cap, and the extra re-reads are asserted.
   - The report gains `source_hits` and `source_misses`.

## Results (raw/ab2-final.tsv: final vs baseline, fresh processes, interleaved, 3 reps, medians)
| family | CPU-s | wall s | peak RSS | stored bytes | plan objective |
|---|---|---|---|---|---|
| dev | 17.9 → 15.6 (−13%) | 9.1 → 7.9 | +1.4% | −0.04% | +0.08% |
| holdout | 41.6 → 38.9 (−6%) | 20.4 → 19.3 | −7.4% | +0.02% | +0.01% |
| holdout2 | 62.8 → 51.1 (−19%) | 31.0 → 24.9 | −1.0% | −0.01% | −0.19% |

- raw/ab1-stride-diag.tsv is the C2 run alone: −13/−14/−13%. Same-arm CPU varies 1–7% between runs.
- The plan-objective changes go both ways, which looks like solver perturbation.
- Windowed (raw/windowed-build.tsv, df84-kub-c2.txt):
  - kub: CPU neutral, physical −0.03%.
  - blk48: CPU 31.3 → 29.5 s (−6%), wall −7%, digest identical.
  - Readback exact and verify -deep OK.

## Negatives (measured)
- **Index retention across warmVerify passes** (raw/index-dup.txt). 43% of indexed bytes are rebuilds, and pass 2
  re-indexes all of its bases.
  - A 256 MiB FIFO keep is outcome-exact, but CPU 16.5 → 22.1 s and RSS 0.63 → 1.1 GB. Kept tables leave the
    recycling pool, and only 61 of 199 were reused.
  - Full retention needs ~1 GB for a ≤5% ceiling.
- **Speculative pass-2 trials on ranking top-k:** top4 covers 78% of predicted singles and wastes 23%.
- **Cross-locality probe memo:** 33% probe reuse, −3..7% match time, and it would need the three locality calls
  restructured. Not adopted.
- **Identical-program encode memo** (raw/trial-dup.txt): only empty programs repeat across localities.
- **Compact 32-bit anchor table** (raw/compact-lab-dev.txt): about 4% of the pass, not exact; see IDEAS.md.

## After DF94 (raw/profile-c2-dev.txt, 16.6 CPU-s)
Trial encode is 23% (flate 18%), MatchLocal 20%, index build 20%, solver 11%. Builds are random-insert bound
(17.5–22.5 ns/B, hashing 0.8 ns/B). Recycled tables are 20% faster, and warmPass already uses them.

## Tests (zeros3_df94_test.go)
- MatchLocal equivalence vs a reference matcher (randomized and crafted pairs, all localities).
- Strided matches kept.
- Windowed localities.
- Diagonal reset after copy.
- Plan-source cap, plus outcome-exact under a 64 MiB limit.
- Windowed build table identity: 1/2/4/7 workers, memory and ReaderAt, sampling, read failures.
- Producer identities D/E/O/P regenerated, and the source map regenerated.

## Qualification (frozen engine 592342c18, each lane run once)
- `scripts/validate.sh authority`: PASS. Retire-all lane 2210 pass / 282 skip / 0 fail; native lane 109 / 11 / 0
  (raw/validate-authority.txt).
- Affected-subsystem regression (DF94, DF24/28/30/32, DF42/43/45/50/53/54, DF79/81/84/88, B6/B7, AuthWindowed):
  138 selected, 131 pass, 7 skip, 0 fail (raw/regression-final.txt).
- `scripts/validate.sh fast`: FAIL. 1997 pass, 292 skip, 1 fail: TestDF92LooseInventoryConcurrentPublish, a load-sensitive
  flake already on the baseline (0/40 isolated on both; under 6 concurrent processes 63/240 baseline vs 53/240
  frozen; raw/validate-fast.txt). Not DF94 scope; left untouched.
