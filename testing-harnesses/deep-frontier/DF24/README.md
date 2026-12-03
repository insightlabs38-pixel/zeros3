# DF24 · Incremental optimization: a content-addressed plan cache

**Verdict: DF24_EFFECTIVE.** The optimizer now reuses its immutable analysis
across passes, keyed only by content identities and generation parameters:
fingerprints, verified shortlists, program estimates, delta options per base
list, kept-record layouts, closure read costs, and "settled" partitions whose
unchanged inputs a search already left unchanged. A change costs analysis of
what it affects. On authentic DF20 histories every epoch's plan and pack bytes
are **identical** to the incumbent's, while optimization CPU falls to
**0.21×** (dev) and **0.39×** (held-out). The price is a disposable
`plan-cache/` directory and its writes. On by default; no format change.
[Method](METHOD.md) · [Reproduce](REPRODUCE.md) · [Ledger](LEDGER.md) · [Raw](raw/)

## Lifecycle (DF20 harness, eager whole-store optimize + incremental placement every epoch)

| Lane | Optimize CPU base → DF24 | Plans / packs | Write amp (net device writes ÷ logical) | Final alloc |
| --- | ---: | --- | ---: | ---: |
| dev, 24 releases, 16 epochs | 342.7 → **71.1 s (0.21×)** | identical | 1.10 → 1.34 | 6.4 → 44.5 MB |
| held-out (caniuse, sed), 12 epochs | 106.2 → **41.5 s (0.39×)** | identical | 1.17 → 1.38 | 4.0 → 24.2 MB |
| dev, settle D=3 (scoped by family) | 50.5 → 42.3 s (0.84×) | identical | 1.24 → 1.38 | 6.0 → 32.1 MB |
| dev, cache budget 24 MiB | 342.7 → 156.1 s (0.46×) | identical | 1.10 → 1.26 | 32.0 MB |
| dev, cache budget 8 MiB | 342.7 → 238.5 s (0.70×) | identical | 1.10 → 1.16 | 15.0 MB |
| dev, cache off (control, bd29800) | 342.7 → 359.7 s (1.05×, one sample) | identical | 1.11 | 6.4 MB |

Epochs that only add a small release cost ~1 s instead of ~34 s. Where releases
of the big families keep arriving, the remaining cost is the new analysis itself
(index builds and matching for the new base lists). Before DF24, 80% of
optimization CPU was candidate generation: encoding 48%, verification 28%.
Search was 10% ([profile](raw/baseline-profile.txt)). Because plans are
identical, storage, survivor bytes and signed read latency are unchanged by
construction; nothing in the read, placement, GC or remote paths reads the cache.

**Scaling** (generated families, one new version added; [rows](raw/scale.jsonl)):

| contents | full pass | incremental | unchanged | fresh analysis |
| ---: | ---: | ---: | ---: | ---: |
| 13 | 0.43 s | 0.11 s | 0.02 s | 22.7 → 4.4 MB |
| 49 | 1.45 s | 0.13 s | 0.05 s | 75.9 → 4.4 MB |
| 193 | 4.84 s | 0.25 s | 0.19 s | 299 → 4.4 MB |

Fresh analysis and encodes (21) are constant in store size. A residual O(N)
part remains: feature-entry reads, ranking, and state reports (0.19 s at 193).

## Engine (zeros3.go §16e1, "incremental planning")

- **Default:** `plan-cache/` entries F/D/E/P/L/S/R (see method). Keys bind the
  executable's SHA-256, so any rebuild starts cold. Entries are CRC-32C framed;
  damage is a miss. No fsync. Results that skipped a read failure are not cached.
- **Safety:** a cached option publishes only after apply re-encodes it from
  verified reads, matches its SHA-256 and proves the record. Verify, repair, GC,
  prune and snapshots never consult the cache.
- **Budget:** 256 MiB. A pass never evicts its own working set; once that fills
  the budget it stops writing and reuses part of it. At 8 MiB the earlier
  evict-to-make-room rule dirtied 374 MB, of which 157 MB were deleted before
  writeback (net write amp 1.21 vs 1.16 now).
- **Work interface for DF27:** `OptimizePolicy.WorkBudget` / `-work-budget-mib`
  bounds the bytes a pass analyses afresh and reports `deferred`. Repeated
  bounded passes converge on the unbounded plan (tested), so a scheduler can
  spend fixed slices.
- **Report:** `reuse` (hits/misses per kind, settled partitions, cache bytes),
  `work_bytes`, `deferred`.

## Qualification

Final engine `9c93082` ([receipt](raw/qualification.txt)). Root suite once, one
compiled binary (resumed in disjoint partitions after a container restart):
**1854 PASS, 227 SKIP, 0 FAIL**. Race on DF24/B6/B7/DF17: 0 races. Fuzz of the
entry decoders: 932k executions. Vet, stdlib-only single-file build, source map:
pass. The DF23 binary and stable main ignore `plan-cache/` (verify and gc OK).
Two measurement helpers (B6 `allocStore`, B7 `b7Files`) now exclude the
disposable cache directory. Their assertions are unchanged.

## Limits, negatives, handoffs

- The cache trades disk for CPU: on the dev lifecycle, 38 MB of cache against a
  6.3 MB store (171 MiB logical); net device writes rise from 1.10× to 1.34×
  the logical bytes ingested. Delta options are
  large because exact read pricing needs every COPY span; DEFLATE recovers only
  1.5× ([composition](raw/cache-composition.txt)). Lossy layouts would change plans.
- Settled partitions are exact for the deterministic search up to the float
  context of other partitions' sums, which MinGain's 1% hysteresis absorbs.
  Twin-store tests and every lifecycle epoch matched. Joint placement, oracle
  runs and structural/canonical/compiled options are never memoized. Sketch
  discovery's multi-base refinement is not cached.
- Pre-existing, independent of the cache: a chunk that rots *within* one process
  after the verified chunk cache has read it can still be used to prove a new
  delta. A fresh process fails closed (`TestDF24PlanCacheCannotHideRot`;
  `DF24_ROT_SAMEPROCESS=1` shows the same with the cache off).
- Not addressed: DF17's model gaps (cold reads 1.8×, transition writes 7.5×) and
  survivor repricing. DF24 plans equal the incumbent's and inherit its pricing.
  Real cloud, real media and power loss: NOT RUN.
- **DF25:** new candidate kinds should emit options through `pairOpts` with an
  identity key; they then become cacheable and memoizable without solver changes.
- **DF27:** schedule with `WorkBudget` slices. `reuse`/`deferred` report pending
  work; settled partitions make quiet families nearly free to re-check.
