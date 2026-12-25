# F20 method

## Question

ZeroS3's optimizer keeps its analysis in `plan-cache/` (DF24). The cache is exact but short lived: its keys bind
the executable's SHA-256, and a complete pass evicts every entry it did not use. F20 asks how much analysis a
long-lived store recomputes because of those two rules, whether a semantic identity (what the code computes, not
which binary computes it) can keep that analysis without ever trusting a wrong entry, and what retention is worth.

## Engine builds (disposable worktrees, never pushed)

- Pin a87a40f (DF39 close). Research patches in a disposable worktree, one local commit each
  (`patches/f20-research-p1-p3.patch` = a87a40f..c3605a75 and `patches/f20-research-p4.patch` = c3605a75..a33a2c82;
  both checked with `git apply --check` on a pristine a87a40f checkout, p4 after p1-p3):
  - `ZEROS3_F20_IDENT=sem`: the key binds `rgPlanCacheProducerID` = SHA-256 of a generated source-closure digest
    (`rgPlanCacheProducers`), `runtime.Version()` and GOOS/GOARCH, instead of the executable.
  - Upgrade canary in `sem` mode: an executable not yet listed in `plan-cache/IDENT` turns its first 8 hits per
    kind (F, D, P, L, N) into misses, recomputes them and compares the result with the cached payload: byte for
    byte for D, P, L, N; for F only the content fields (sketch, region features), because F also carries
    store-state chunk prices and sparse pages (patch 3; patch 2 compared bytes and false-failed). Any difference
    purges every entry the pass did not write and removes the executable from IDENT (patch 3; patch 2 kept the
    trust, so a rollback reused a mutant's entries); agreement appends the executable to IDENT.
    `ZEROS3_F20_CANARY=0` disables it (control).
  - `ZEROS3_F20_RETAIN=1`: a complete pass keeps unused entries within budget (LRU only).
  - `ZEROS3_F20_KINDS`: kinds read and written (ablation). `ZEROS3_F20_PCLOG`: an event log per cache access
    (op, kind, key prefix, semantic-shadow key prefix, bytes); the shadow key is the same key with no code
    identity, so a miss can be attributed (compulsory, identity change, evicted, purged, canary).
- `code/pcident`: go/types static closure of the cache producers (roots per kind), conservative over dynamic
  dispatch (every method of a name an imported interface can call), digest over the printed declarations.
  - Patch 4: `ZEROS3_F20_EVICT=value`, value-ranked eviction under budget (DECISIONS D12).
- Build series (`raw/builds-v2.tsv` patch 2, `raw/builds-v3.tsv` patch 3, `raw/builds-v4.tsv` patch 4): e0 (patch), e0r (same directory rebuild), e0p (other worktree path),
  e0t / e0t2 (`-trimpath` in two paths), e1 (doc-only commit), e2 (CLI usage string commit), e3 (sketch size
  16 -> 12 in `rgGraph.generate`, digest regenerated), e3m (the same change, digest NOT regenerated: mutant m1).
  v3 adds r0, r0p, r1, r2, r3: the same commits built with `-trimpath -buildvcs=false` (`code/build_v3.sh`).
- Digest guard (`code/gen_ident.sh` + `raw/guard/digest-guard.tsv`): regenerate the closure digest at each commit
  and compare it with the committed constant.

## Workload and trace

- Dev corpus: F19's dev split (`fetch_f19.py dev`, 2,502 objects, 154.8 MB; npm registry, sha512-checked).
- `code/make_trace_f20.py`: 24 epochs, 2,569 ops. Arrivals 0..13; idle 14; a collection package and an alias
  family's copies deleted at 15; keep-last-2 prune at 16; recurrence at 18 (deleted files return under old keys,
  an alias returns under a new key); held-back last versions at 19; rnd churn at 20; idle 21..23.
- Lane driver `code/run_lane.py`: per epoch, the epoch's writes through the in-process applier (test binary,
  `code/zeros3_f20_apply_test.go`), then `authority optimize -apply` as a fresh CLI process of that epoch's
  binary; gc at 16; gc + repack + compact + gc at 21. Every lane replays the same trace on a fresh store.

- Holdout: HOLDOUT.md (frozen before the fetch), `code/fetch_f20.py holdout`, trace seed 2002, `code/batch_h.sh`.

## Lanes

| Lane | Schedule | Engine env |
| --- | --- | --- |
| static | e0 all epochs (no upgrade: upper bound of reuse) | |
| off / off-cur | e0 / upgrade schedule, cache off (correctness reference) | `ZEROS3_PLAN_CACHE=off` |
| cur | e0 0-5, e0p 6-8, e1 9-11, e2 12-14, e3 15-17, e2 18-23 (rollback) | |
| sem | same schedule | `ZEROS3_F20_IDENT=sem` |
| sem-m1 / sem-m1-nc | e3m instead of e3 at 15-17, with / without canary | `IDENT=sem` (`CANARY=0`) |
| *-ret | as named, complete passes keep unused entries | `ZEROS3_F20_RETAIN=1` |

Measured per step: child CPU (user + system), wall, max RSS, reuse counters, applied-plan digest (SHA-256 of the
report's `changes`), plan-cache and store allocation (st_blocks; store without disposable caches).
Exactness per lane: every current and retained history version the trace implies is read in full and hashed
(F19 read-back test), then `verify -deep`.

Batches: A (`code/batch_a.sh`: static, off, cur, sem, m1 variants, retention), B (`batch_b.sh`: kind ablations
`static-noX`, 8 MiB budget, cache off on the upgrade schedule, no-prune probe), C (`batch_c.sh`: patch 3 reruns
and reproducible-flag schedule), H (holdout), 4 (`chain4.sh`: patch 4 at 8 and 16 MiB with same-binary controls).

## Derived analyses

- `code/analyze.py LANES REF`: per lane and epoch CPU, hits, misses by cause (compulsory, identity change,
  evicted by a complete pass or by budget, purged, canary, value-evicted), plan digest against REF.
- `code/lifetime.py`: per entry instance (a key written again after removal is a new instance) first reuse
  distance, reuse after k identity changes and across the rollback, useful vs dormant entry-byte-epochs.
- `code/kindvalue.py`: a kind's value = optimize CPU of `static-noX` minus `static`, per resident MiB.
- `code/cachesim.py` (model, not a measurement): replays the static lane's request stream under a byte budget for
  the engine's rule, patch 4's rule, LRU, GreedyDual-Size and two hindsight heuristics; a non-compulsory miss is
  charged its kind's value per requested byte. Calibrated against the measured 8 MiB lane (17% low); it cannot
  see the extra requests a miss triggers.
- X1 retrospective (`code/retro_build.sh`, `retro_snapshot.sh`, `retro_run.py`): DF24 to DF39 close releases
  built with one research line that fixes the executable term of the key to zeros (`ZEROS3_F20_FIXEXE=1`,
  DECISIONS D6). The oldest release (DF24) writes a snapshot store (dev epochs 0-13, no optimize); every release
  plans it from a cold cache (no -apply). Release pairs are compared entry by entry: an entry with the same key in
  both (same cache version, policy, kind and inputs) is either byte-identical (the upgrade could have reused it)
  or not (the upgrade changed that analysis). `code/pcident` digests per release (DF32 onward; DF24 to DF31 lack
  the root `rgGraph.pairBegin`).
- Poison (`code/poison.py`, provenance not integrity): a store after dev epochs 0-2 with optimize -apply each
  (warm cache) plus epoch 3's writes; each variant damages the cache (payloads swapped between same-kind entries and
  re-framed with a valid CRC, per kind and all kinds; truncation; garbage files; directory removed mid-pass), runs
  optimize -apply, then the exact read-back and `verify -deep`; compared with the undamaged control.
- Patch 4 verdict (`code/p4_eval.py`): totals of the 8 and 16 MiB pairs from `chain4.sh` (same bin4, rule off and
  on) against the unbounded `static` (bin2) and `static3` (bin3) lanes, as frozen in DECISIONS D12 and D12a.
- Engine tests: the 15 plan-cache tests (`TestDF24PlanCache*`, `TestDF28PlanCache*`, `TestDF28SpaceGateTrimsPlanCache`,
  `TestAuthorityPlanCacheNeverHidesPhysicalCorruption`, `TestDF24IncrementalLifecycle`) on the patch-4 tree with each
  switch combination (`raw/tests/plancache-tests.tsv`); run after the timed lanes.
- `code/lines_probe.py` (registry metadata only): how often keep-last-N by key removes an arriving release's
  natural base (F21 gate).

## Controls and limits

One 4 vCPU host, page cache not dropped, one sample per lane unless stated. CPU is child rusage, which
contention inflates less than wall; lanes ran one at a time. The canary only covers kinds whose recomputation is
comparable within one pass (F, D, P, L, N); E and R accumulate across passes and S is a marker.
Disclosed overlaps: the holdout fetch, three pcident runs and one `go vet` ran while dev lanes were timing (each
seconds of CPU on a 4 vCPU host; CPU is child rusage, so the lane's own time is little affected); a `go vet` of
the patch check (09:37Z) overlapped the holdout sem3 lane. The X1 builds and
the poison runs are not timed results. Holdout lane stores reuse the dev lane names under run/ after the dev
lanes were verified. Budget lanes vary more between runs than unbounded ones: two
8 MiB engine-rule lanes (bin2 and bin4, switches off) totalled 569.4 and 643.3 CPU-s, which is why D12 compares
each value lane with a same-binary control run next to it.
