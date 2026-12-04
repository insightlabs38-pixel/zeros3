# F18 state

- Batch: F18 Unexplored frontier discovery and experimental validation
- State: **closed COMPLETE** (claimed 2026-12-04T02:35Z, closed 2026-12-04T04:40Z; the close commit releases the lease)
- Run token: d9d13c0dbb516f65bd0705e147b37552
- Lease: released at close (last checkpoint lease 2026-12-04T05:21:13Z, commit 2e61b38)
- Audit branch tip at claim: 16e46e8 (F17 close: LIMITED)
- Predecessor: F17 closed LIMITED at 16e46e8 (terminal close verified on remote)
- Primary source pin: 48f26a3 (DF31 close, DF31_EFFECTIVE); tested engine ce93ff3 (no .go/go.mod change between them)
- Development state at claim: research/next ca15d64 (Q1 active, provisional, not a stable baseline)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e (unchanged)
- Launch context: launched alone by the owner's coordinator after F17 closed. Coordinator assignment: F18 only,
  no successor; owner away.

## Next step
None in F18 (closed). The ranked next experiments are in FRONTIER_INDEX.md and FRONTIER_QUEUE.tsv; no successor is
claimed.

## Progress
- 2026-12-04T02:35Z: claim.
- 02:39Z: adaptive start read F14 synthesis, F15-F17 README/DECISIONS/IDEAS, DF28-DF31 reports. Largest open system
  gap: cold whole-store optimize CPU, ~100x restic's backup CPU (DF28 handoff 1), untouched by DF29-DF31 and F15-F17.
  Holdout selection frozen in HOLDOUT.md before any holdout fetch. Dev workload fetched (code/fetch_f18.py dev):
  154,827,073 B, 2,502 objects (raw/manifest-dev.tsv).
- 02:41Z: engine built from 48f26a3 (zeros3.go sha256 ee47a34d..., = DF31's tested engine) with Go 1.27.0, which the
  go command downloaded itself (root go.mod; fresh container). Research binary zeros3-prof adds only a CPU-profile hook
  (code/zeros3_f18prof.go + one `defer` line in main; tooling, not a candidate).
- 02:42Z: dev ingest (in-process PutObject path): 1.34 CPU-s, store 150.5 MB (raw/ingest.jsonl).
- 02:44Z: dev engine lane (profiled binary) finished: optimize 131.4 s wall, 383 CPU-s, maxrss 594 MB; maintenance
  chain to verify -deep OK (raw/engine-dev-prof.jsonl). The optimize report was lost to a parser bug in the lane
  script (CLI prints indented JSON); fixed, lane rerun with the pristine binary for the report.
- 02:48Z: profile decomposition (raw/prof-dev-default.pprof): Go garbage collection is ~2/3 of optimize CPU
  (runtime.gcDrain 226 s cum of 380 s sampled, sweep 34 s more). The engine path (main.main) is 124 s: candidate
  generation 88 s (trial encodes xdEncodeOpsPol 55 s, of it payload compression 45 s; matcher 19 s; index 8 s),
  apply 30 s (re-encode of winners 25 s, warm verify 8 s), solver plus local search 8 s. The CLI sets GOGC=25 and a
  192 MiB soft memory limit for offline maintenance while the process grows to ~600 MB resident.
- 02:53Z: GC matrix (raw/matrix-gc.jsonl; same plan in every lane, 39 changes, planned 41,821,433 B): CLI default
  374 CPU-s / 129 s wall / 584 MiB RSS; GOGC=25 without the soft limit 64 CPU-s / 51 s / 730 MiB; GOGC=100 without
  limit 54 CPU-s / 50 s / 1,092 MiB; GOGC=100 with the limit 330 CPU-s (that lane overlapped a test-binary build;
  rerun queued). Final store 43,782,144 B in every lane but one (43,786,240 B: one 4 KiB block, same plan). CDC-only
  maintenance of the same ingest: 67,457,024 B. Planning is ~1.2 cores once the collector stops thrashing.
- Correction recorded in RECONCILIATION.md: the ~3.4 cores seen in the first run were GC workers.
- 03:02Z: soft-limit matrix (raw/matrix-lim.log, raw/matrix-gc.jsonl): GOGC=25 with limit 384 MiB 339 CPU-s, 512 MiB
  128 CPU-s, 640 MiB 64 CPU-s; GOGC=100 with the 192 MiB limit, clean rerun, 370 CPU-s. Same plan everywhere. The
  thrash is the soft limit below the live heap (gctrace: 17,864 cycles, live heap median 389 MB, max 560 MB).
- 03:04Z: candidate patch F18-001 (patches/F18-001_adaptive_soft_limit.patch): the soft limit follows the live heap
  (never below -max-memory-mib). Dev at CLI defaults: 67.5 CPU-s, 51.8 s, 711 MiB RSS, same plan and final bytes,
  verify OK (raw/matrix-adapt.jsonl).
- 03:12Z: knob and hook lanes, no soft limit (raw/matrix-knobs.jsonl, raw/matrix-hooks.jsonl): -locality 32 keeps the
  bytes (43,786,240 B) at 0.57x CPU; -candidates 1 loses ~37% of the reduction (H-A refuted for the engine's own
  discovery); plan replay (discovery returns the default plan's bases) 20.4 vs 69.7 CPU-s, so search is ~70% of
  planning CPU; newest-anchored same-key chains (nextN) 43,929,600 B vs oldest-anchored (prevN) 50,270,208 B.
- 03:13Z: read-back harness bug found and fixed: newStreamReader is the CDC-only reader and bypasses authority, so
  reads of delta-converted objects failed in the harness. A real HTTP GET (zeros3 serve on loopback, SigV4 curl)
  returned correct SHA-256s for the same objects. TestF18Read now uses headServed + openServedReader (the GET path);
  batch 2 read results are void and rerun in batch 3. Not an engine defect.
- 03:15Z: batch 3 started (code/run_dev_batch3.sh). RSS figures are MiB (maxrss_kb/1024); earlier "MB" for RSS
  means MiB.
- 03:24Z: batch 3 done. Peak heap of optimize alone 520 MB (raw/heap-dev-optimize.pprof): source window cache
  (manifestBytes) 143 MB, per-option copy lists (layoutDelta) 138 MB, shortlist-verified match programs held for a
  block (warmVerify -> Match) 165 MB, indexes 16 MB. CPU without the soft limit (raw/prof-dev-limoff.pprof, 66.9 s
  sampled): GC 12-14 s; candidate generation 38.7 s (trial encodes 19.6 s, of it DEFLATE 15.3 s; matcher 11 s;
  index 5.7 s); warm verify 4.6 s; apply 8.6 s (re-encode 7.4 s, LZRC 4.0 s). Knob/hook lanes rerun with read-back:
  every current and history object exact in all 12 lanes (raw/matrix-knobs2.jsonl, raw/matrix-hooks2.jsonl).
- 03:26Z: pricing experiment (TestF18Price, raw/price-dev.jsonl, 348 programs, every trial blob decoded by the
  independent applier): the engine's program estimate is 0.52-0.64x the trial bytes and misranks; choosing
  (base, locality) per target by estimate loses 4.2% of the best trial bytes (ts-js 14.8%). The estimate prices the
  matcher program, not the encoder's residual/demote transform (locality-256 programs: 8 MB of literals, estimate
  2.3 MB, trial 2.2 MB; locality 0: estimate 1.9 MB, trial 3.3 MB). Estimates cost 1.5% of trial encode time.
- 03:31Z: estimate gates (research patch code/zeros3_f18gate.go, binary zeros3-gate, raw/matrix-gate.jsonl):
  keeping the 1 (2) best-estimated candidates saves 24.3% (28.4%) vs default 35.1% at 0.40x (0.58x) CPU, so H-A
  is refuted for estimate-first selection too; estimate-chosen locality per base keeps the bytes (43,741,184 B) at
  0.71x CPU, -locality 32 alone at 0.64x. Reads exact (3 timed repeats).
- 03:30Z: exact chain model (code/chain_model.py, raw/chain-model-dev.jsonl; edge = min trial bytes over localities,
  root = zlib-6): the depth-2 optimum with the newest version a root costs +0.0-2.3% over the unconstrained optimum;
  depth 3 gains 0.3-2%; star at newest +24-44%; an online write-time reverse policy +12-38% (9-16 encodes); the
  engine's default plan, priced in the same units, +8% (esb-elf), +25% (ts-js), +85% (mime-json). Model units only;
  the engine also prices reads and shared CDC chunks. Engine test: per-family lanes with the model's optimum offered
  through the plan hook (code/run_dev_batch4.sh), started 03:31Z.
- 03:36Z: per-family stores (raw/matrix-fam.jsonl, code/run_dev_batch4.sh; each V family alone): default vs CDC
  ts-js -69.7%, esb-elf -63.7%, mime-json -37.3%; -locality 32 identical bytes at 0.57-0.61x CPU; newest-anchored
  same-key candidates (nextN) beat the default plan on esb-elf (8,880,128 vs 9,244,672 B, -3.9%; planned objective
  10.88M vs 11.30M) and lose 0.8% (ts-js) and 3.1% (mime-json); oldest-anchored (prevN) loses 17-90%. The chain model's
  optimum offered through the plan hook is far worse in the engine (ts-js 5,550,080 B, esb-elf 12,177,408 B): the
  model's objective (trial DEFLATE bytes, zlib roots) is not the engine's (LZRC recode, shared CDC chunks, read
  pricing), so the model's "engine plan +8-85%" is a model artifact, not a planner gap.
- 03:37-03:48Z: batch 5 (is the esb-elf gap discovery or search?): the exhaustive `-algorithm oracle` lane on ts-js
  ran 10.5 min at 100% CPU without finishing and was stopped (time box; F17 saw the same heavy tail). Rerun without
  oracle lanes (code/run_dev_batch5b.sh): 8 candidates, and region discovery plus the 4 nearest newer same-key
  versions (zeros3-gate ZEROS3_F18_ADDNEXT=4, binary sha256 388afe65...; earlier gate lanes used 2d3c314e...,
  identical behaviour with ADDNEXT unset).

  Result: the default plan reappears unchanged in both (objective 11,300,157 on esb-elf; 66-72 options; 6,291-7,701
  of 400,000 evaluations), while nextN, whose candidates are contained in the addnext4 lane's (2 of 4 newer
  versions were added; the rest were already discovered), finds 10,883,753 (-3.7%; final 8,880,128 vs 9,244,672 B).
  The search stops in a local optimum: a coordinated 3-node move under depth <= 2. searchGroups' exact pass is capped
  at 2^10 combinations with read pricing. Finding F18-004 (LOST_OPTIMIZATION, dev; holdout H-7). Union on the
  whole dev store: same bytes as default (43,782,144 B), 68.3 CPU-s; with -locality 32 42.4 CPU-s.
- 03:53-03:56Z: controls on dev (raw/controls-dev.jsonl, raw/restic-dev.jsonl): zstd 1.5.5 --patch-from -19
  --long=27 chains ts-js 1,861,391 B (reverse 1,865,293), esb-elf 7,506,831 (7,497,680), mime-json 22,343 (22,128);
  xdelta3 -9 is +1.6% (ts-js), +22% (esb-elf) and +7% (mime-json) over zstd. Orientation is a wash for both tools (<= 0.3%). Engine
  per-family stores are 1.61x (ts-js) and 1.23x (esb-elf; nextN 1.18x) the zstd chain; the zstd anchor alone is 59%
  (ts-js) and 47% (esb-elf) of its chain, so most of the gap is the root's compressor, not delta choice (not
  attributed inside the engine). restic 0.17.3 on all of dev: 67,280,896 B (CDC + zstd), the engine's CDC store
  67.4 MB, optimized default 43,782,144 B (0.65x restic). All control members decoded exactly.
- 03:55Z: severe-finding recheck at 48f26a3 (raw/recheck-severe-48f26a3.log, the F8/F14 reproducers unchanged):
  F8-002 still reproduces (a store-copy backup restored after the original's prune and collect reads 2 of 6
  acknowledged objects as missing: remote pack deleted). It remains HIGH and open (DF31: owner decision pending).
  F14-001 is fixed: collect refuses with "live data is missing or damaged ... nothing deleted" in both the one-stub
  and all-stubs variants; after restoring the local copy all 6 objects read exactly and verify -deep is clean.
- 03:57Z: holdout acceptance rules H-1..H-8 frozen in HOLDOUT.md (before any holdout byte was fetched). Research gate
  patch regenerated (patches/F18-research-gate.patch, 369 lines, applies to 48f26a3 and builds).

- 03:58Z: holdout fetched (192,422,021 B, 3,018 objects: vue-js, rdom-js, lcss-node, bcd-json V families, npmC,
  tgz, rnd, small; registry digests checked; manifest raw/manifest-holdout.tsv) and ingested; code/run_holdout.sh
  running the frozen lanes. Whole store so far (raw/holdout.jsonl): CDC 56,487,936 B; default 343.6 CPU-s / 116 s /
  588 MiB vs no limit 59.4 / 45.7 / 733, identical plan (28 changes, 35,345,392 planned bytes) and final 37,666,816 B
  (H-1 PASS); adaptive patch 63.1 CPU-s / 704 MiB, identical (H-2 PASS); loc32 37,867,520 B (+0.53%: H-3 FAIL on
  bytes) at 0.60x CPU; gloc 37,851,136 B (+0.49%) at 0.80x (PASS); cand1 and est1 keep 82.2% and 81.1% of the
  reduction (H-4 holds, higher than dev's 63-69%).
- 04:08Z: FINDINGS (F18-001..009, holdout fields partly pending), DECISIONS, FRONTIER_INDEX and FRONTIER_QUEUE
  drafted; F18-006 records the F8-002 recheck (HIGH, still reproduces) and is published at this checkpoint.
- 04:07-04:08Z: a `go vet` of the gate worktree overlapped the lcss-node/bcd-json per-family holdout lanes; their
  wall times may be perturbed (CPU-s and bytes are per process and unaffected).
- 04:12Z: holdout done (code/holdout_eval.py raw, every lane verify -deep OK and every object read back exactly):
  H-1, H-2, H-3 gloc, H-4, H-5, H-8 PASS; H-3 loc32 FAIL (+0.53% bytes); H-6 FAIL (chain model: newest root costs
  +5.0% on bcd-json and +8.6% on vue-js, 0 on rdom-js and lcss-node); H-7 FAIL (0 of 4 families: nextN never beats
  addnext4's objective; addnext4 is better by 0.0-13.6%), so F18-004 stays PROBABLE as one dev instance.
  Unexpected: union (default discovery plus the 4 nearest newer same-key versions) 37,072,896 B, -1.58% vs default,
  objective 58,514,379 vs 58,615,839, at 68.7 CPU-s (1.16x limoff); per family addnext4 is -29.2% bytes on bcd-json
  and -7.8% on vue-js, equal on rdom-js and lcss-node. Dev showed no change. bcd-json plan: the default keeps two CDC
  roots (5.6.10, a hub that three versions use, and the newest 5.6.25); addnext4 encodes the hub against the newest,
  one root. Discovery shortlists bases by pairwise estimate (the newest ranks last for the hub), so it never offers
  the key's forced root (the newest stays CDC under -order newest). Pricing on holdout: estimate-chosen picks lose
  3.19% of the best trial bytes (dev 4.2%); fixed locality 32 per pair loses 3.6-23% (bcd-json 23%). Controls:
  engine 0.73x restic (51,650,560 B); per family the engine default is 1.34-3.21x the best zstd chain (vue-js 2.44x,
  rdom-js 2.01x, lcss-node 1.34x, bcd-json 3.21x), the zstd anchor 42-74% of the chain.
- 04:13Z: F8-001 recheck (code/recheck_f8001.sh, raw/recheck-f8-001-48f26a3.log, F8's e1 reproducer unchanged):
  fixed. eacces, nosidecar and magic: collect refuses ("cannot be read" / "no valid sidecar" / "live data is missing
  or damaged ... nothing deleted"), remote objects 6 before and after, victim object present. The injected local
  damage itself still makes k004 unreadable in nosidecar and magic (the reproducer does not repair it); the remote
  copy is kept. Run 1 (raw/recheck-f8-001-48f26a3-run1-scratch-not-traversable.log) put the scratch under a 0700
  directory, so the eacces variant stopped at mkdir; rerun with a traversable scratch.
- 04:13Z: gate binary rebuilt with two more research flags (sha256 437dd0e5...): ZEROS3_F18_ADDROOT (offer each
  version its key's newest version, the forced root) and ZEROS3_F18_LEVELSTART (one more search start per partition
  of 2..8 nodes: enumerate depth levels, cheapest allowed option per node, engine objective, local search, keep if
  better). Both off by default; the holdout lanes used the earlier gate build, identical with both unset.
- 04:16Z: level start on the dev instance of F18-004 (esb-elf, default candidates): objective 11,300,157 ->
  10,846,903 (-4.0%, below nextN's 10,883,753), final 9,244,672 -> 8,880,128 B (-3.9%), 112 selections evaluated,
  search 2.0 -> 2.4 s, optimize CPU unchanged (42.4 vs 43.3 CPU-s). ADDROOT adds nothing on esb-elf (the newest was
  already discovered). The gate patch apply-and-build check (04:16-04:17Z) overlapped the esb-elf addroot+lstart lane;
  its wall time may be perturbed.
- 04:20Z: second holdout (H2) selection and rules R2-1..R2-5 frozen in HOLDOUT.md and pushed (96bc465) before the
  fetch: the forced-root candidate and level start were built after seeing holdout 1, so holdout 1 cannot confirm
  them. H2 fetched 04:20:16-04:20:25Z (34,497,315 B, 30 objects, five version families; raw/manifest-holdout2.tsv);
  the fetch overlapped the exploratory rdom-js/lcss-node lanes (their wall times may be perturbed).
- 04:20Z: exploratory per-family so far: ADDROOT reproduces addnext4 exactly on vue-js (-7.79% bytes, objective
  -2.53%) with the newest version as the only added base; level start improves nothing on ts-js, mime-json, vue-js
  and rdom-js (the default plan is already its local optimum there), only on esb-elf.
- 04:25Z: exploratory per-family lanes done (raw/explore-fam.jsonl; all exact). ADDROOT gives exactly addnext4's
  plans on all seven families: vue-js -7.79%, bcd-json -29.23% (objective -2.98%), no change on the other five; it
  costs +16-21% optimize CPU where it changes the plan (vue 2.2 vs 1.9, bcd 9.7 vs 8.0 CPU-s), within noise elsewhere.
  Level start improves only esb-elf (-3.94%); on lcss-node and bcd-json it evaluates 80-105 selections and finds
  nothing. Combined lanes are the sum of the two. `git apply --check` of all three patches on 48f26a3: OK (04:26Z).
- 04:27Z: exploratory whole stores (raw/explore.jsonl; verify -deep OK, read-back exact): ADDROOT on the holdout
  store gives exactly the frozen `union` lane's 37,072,896 B (-1.58% vs default) at 64.2 CPU-s (1.08x the no-limit
  59.4; union 68.7), 2,067 vs 2,049 encodes, peak RSS 748 vs 733 MiB; bcd-json history reads 0.28 s vs 0.35 s
  (no-limit lane). On the dev store ADDROOT changes nothing (43,782,144 B, 61.8 CPU-s). Level start on the whole
  holdout store: 34 partitions, 961 selections, no improvement. Queued after H2 and the root split:
  code/run_explore2.sh (level start on the whole dev store, where esb-elf's partition sits).
- 04:29Z: H2 done (raw/holdout2.jsonl, code/holdout2_eval.py; every lane verify -deep OK and read back exactly).
  R2-1 PASS (no lane worse than default in any family); R2-2 FAIL (level start <= -0.5% in 0 of 5: rollup-node
  -0.21%, objective -1.07%; others 0); R2-3 PASS (ADDROOT three-js -3.81%; objective also lower on lodash-js -2.3%
  and tsdom-dts -0.65% at equal bytes); R2-4 PASS (both/default optimize CPU 1.039x); R2-5 PASS (both 0.9950x
  default bytes). ADDROOT is confirmed on a split built after it was designed; level start is not.
- 04:29Z: root split (raw/rootsplit.jsonl). The zstd column of the first run read 0 because zstd skips symlinked
  inputs; sizes recomputed from stdin over the same files (gzip's figure changes only by the stored file name) and
  the script fixed. Each family's newest version alone costs 1.24-1.81x `zstd -19 --long=27` of the same file net of
  the 28,672 B fixed store cost (mime-json 1.00x) and 1.06-1.31x `gzip -9`; the root explains 52-66% of the gap
  to the best zstd chain on esb-elf, ts-js and lcss-node, 26-39% on mime-json, bcd-json, rdom-js and vue-js.
- 04:31Z: code/run_explore2.sh (exploratory): level start on the whole dev store 43,417,600 vs 43,782,144 B (-0.83%,
  objective -0.75%; 1 of 20 partitions improved: esb-elf's) at 61.9 CPU-s (no-limit lane 64); with ADDROOT the same.
  Both level-start gains so far are in native-binary families (esb-elf, rollup-node); lcss-node, also native, gained
  nothing. Queued: code/root_block_ctl.sh (root files coded per 64/256 KiB block by zstd and gzip, a control only).
- 04:33Z: predecessor-primed control (code/root_prev_ctl.py; raw/rootsplit.jsonl F18_ROOTPREV): each 64 KiB block
  of a root coded by zstd -19 with the previous block (or its last 32 KiB) as patch reference recovers 44-66% (33-53%)
  of the per-block loss against whole-file zstd. Control only; no engine change.
- 04:36Z: FINDINGS (F18-001..010) regenerated by code/make_findings.py (confidence column holds the bare keyword, the
  reason is appended to impact); FRONTIER_QUEUE.tsv (37 rows) by code/make_frontier.py with a numeric rank; IDEAS,
  DECISIONS, FRONTIER_INDEX, README, METHOD, REPRODUCE and RECONCILIATION updated for the exploration, H2 and the
  root split.
- 04:40Z: close. Main 2ac9caba60cc050a595cefef7b791aa718803c0e unchanged; research/next is 07639e8 (advanced
  since the claim by others; F18 never wrote to it); every F18 commit touches only testing-harnesses/audits/F18 and
  carries the required identity. All three patches pass `git apply --check` on 48f26a3. Scratch engine stores
  deleted; corpus, binaries and worktrees stay unpublished.

## Decisions made while the owner was away
- Primary baseline 48f26a3 (DF31 close), newest closed development batch; Q1 (research/next ca15d64) changes only
  the t1run test runner, no engine source, so 48f26a3 is also the latest engine.
- Principal track chosen: work-efficient exact representation selection (cold optimize CPU vs stored bytes), because
  it is the largest measured system gap no batch has attacked at the algorithm level (RECONCILIATION.md).
- Holdout rules were not changed after the fetch. Failed rules (H-3 loc32, H-6, H-7) are reported as failed; the
  forced-root and level-start lanes run after the holdout are labelled exploratory and are not ruled on.
- The oracle lane was time-boxed (10.5 min) and is not repeated; level start is the bounded alternative.
- After H2: the forced-root candidate is recommended INTEGRATE_CANDIDATE (verified on a split frozen before fetch,
  no family worse in 12); level start is HOLD as a default and DEEPEN as a search-quality question (R2-2 FAIL).
- Close verdict COMPLETE: every required deliverable exists and the scoped questions were answered with frozen
  holdouts; what is open is recorded as next experiments (FRONTIER_INDEX), not as unfinished F18 work.
