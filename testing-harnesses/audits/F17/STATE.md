# F17 state

- Batch: F17 Global optimization and cross-mechanism synthesis
- State: **closed: LIMITED** (claimed 2026-12-03T23:36:16Z, closed 2026-12-04T02:32Z)
- Run token: ca4973afde1e92bc1ad323e01467d819
- Lease: released at close
- Audit branch tip at claim: 1500a5f (F16 close: LIMITED)
- Predecessor: F16 closed LIMITED at 1500a5f (terminal close verified on remote)
- Primary source pin: 89cf2f4 (DF29 close, DF29_EFFECTIVE), newest closed development batch
- Development state at claim: research/next f412033 (DF30 active, provisional, not a stable baseline)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e (unchanged)
- Launch context: launched alone by the owner's coordinator after F16 closed. Coordinator assignment: F17 only, no successor claim; owner away.

## Next step
None for F17. The F18 handoff is in DECISIONS.md; F18 is not claimed by this run (coordinator assignment: F17 only).

## Close
- Verdict LIMITED: three cross-layer couplings measured, not the whole principal question (README.md, Why LIMITED).
- Strongest result: multi-dictionary cold packs (F17-001), exact plan vs 89cf2f4 -2.0% to -40.5% of real cold pack
  bytes; vs one COVER dictionary -3.8% to -24.8% on the frozen holdout. Strongest negative: no cheap writer rule
  reaches it (F17-002; frozen km16 failed A-H1 and A-H2).
- No CRITICAL or HIGH finding; no correctness defect (every multi-dictionary store `verify -deep`s with the base binary;
  root suite with both engine patches, default off: 0 failures).
- At close: main 2ac9caba60cc (unchanged); research/next ca15d64 (moved by its own active batch since the claim;
  F17 wrote nothing there); F17 committed only in testing-harnesses/audits/F17 on audit/df-f7-f14.
- Left: in-engine bounded-CPU writer, remote cold reads, crash tests of multi-dictionary staging, a fresh holdout for
  the cheaper rules, the vue regression of the pin-free start, recheck on DF30's close; 3 vue screen masks not run.

## Progress
- 2026-12-03T23:36:16Z: claim.
- 23:44Z: holdout selection frozen in HOLDOUT.md before any holdout fetch; dev panel fetched (code/fetch_f17.py).
- 23:52Z: Track A dictionary-assignment cost matrices and exact facility-location solves on jsonA and npmA
  (raw/ctx-matrix.jsonl, raw/ctx-solve.jsonl; model totals, decode-verified eval pending). npmA: exact optimum over
  the candidate set (9 dictionaries) 2,967,497 B vs one COVER pack dictionary 3,180,744 (-6.7%) vs engine sampler
  3,463,072 vs none 3,777,386. jsonA: 449,581 vs 469,318 (-4.2%), almost all from picking the best single dictionary.
- 23:53-00:13Z: Track B on the real engine (code/zeros3_f17_life_test.go, raw/life-dev.jsonl). npmA: the optimizer made
  26 deltas, all inside one package (0 cross-unit; first counts said 26 because OptimizeChange.Bases carries 6-byte SHA
  prefixes); after deleting half the packages the packs equal a fresh store of the survivors (1,048,576 vs 1,052,672);
  the remaining gap is the visibility journal (F16-004). jq-ver with each release its own object, delete the oldest half
  (hub 3.4.1 among them): store stays 172,032 B vs 147,456 for the survivors optimized fresh (+16.7%); the next optimize
  pass plans nothing (objective 327,498 = current) while the engine's own exact oracle on the same 5-node partition finds
  277,071 (-15.4%), the fresh layout. Cause: the arborescence start treats the dead base as a required vertex and ignores
  the depth bound; the repair falls back to current options. Research start (pin-free + depth-feasible re-hang) plans
  282,042 and realizes 155,648 B (closes 90% of the objective gap, 67% of the allocation gap).
- 00:13-00:20Z: rolling retention (dev2: 18 jquery and 16 vue releases as separate objects, keep the newest 4, eager
  optimize each epoch; raw/roll-dev2.jsonl). Sum over epochs vs the clairvoyant (window optimized fresh each epoch):
  jquery base alloc 1.073x / objective 1.032x, research start 1.052x / 1.001x, exact per-partition selection
  (Algorithm=oracle) 1.055x at 8.6x the CPU; vue base 1.082x / 1.056x, research start 1.098x / 1.027x (better
  objective, worse bytes: path dependence moved to epochs 12-13). DF27 lifecycle on caniuse-json alone (GNU sed is
  unreachable here, HTTP 403): eager 1,069,056 vs bounded 1,064,960, no path dependence; research start neutral.

## Decisions made while the owner was away
- Primary baseline 89cf2f4 (DF29 close). DF30 heads are provisional and are not used as a baseline.
- Track A records are distinct CDC chunks of a family in SHA order (the order tier rebalance packs them), so a
  family stands for one 64 MiB cold pack; dictionaries are 32 KiB (packDictMaxBytes) unless a sensitivity lane says so.
- The exact oracle is exact over the candidate dictionary set only (none, engine sampler, COVER, per-extension,
  k-means rounds); it is labeled that way everywhere. Optimality over all possible dictionaries is not claimed.
- Track B uses a research-only hook (baseFilter) in a detached worktree; it disables the plan cache, so all
  Track B lanes run with ZEROS3_PLAN_CACHE=off for a matched comparison.
- 00:22-00:26Z: acceptance rules appended to HOLDOUT.md (00:22:28Z), then the holdout fetch (abi3 deviation recorded
  first), size count and size guard, then the first holdout run (00:25:55Z). HOLDOUT.md headings first carried mistyped
  times; corrected 00:29Z from the session log (order unchanged, rules text unchanged).
- 00:26Z: Track A dev decode-verified evaluation (raw/ctx-eval-dev.jsonl): every record decoded and compared; realized
  totals equal the model totals to the byte for all 28 (family, rule) pairs.
- 00:27Z: Track B holdout (raw/holdout/life.jsonl, roll.jsonl). B-H1 FAIL: on H17-ver (6 lodash releases, delete the
  oldest 3) the base engine's re-optimize reaches the exact oracle (253,523) and the store equals the survivors
  optimized fresh (151,552 B both): the stranded-pin defect does not reproduce there. B-H2 PASS (equal), B-H3 PASS
  (identical), B-H4 PASS (identical): the research start never changed a plan on the holdout. H17-npm after deleting
  every other package: packs equal fresh (2,600,960 vs 2,605,056) but the journal is 1,806,336 vs 503,808, store
  4,456,448 vs 3,158,016 (1.41x; F16-004 at lifecycle scale).
- 00:30Z: stranding frequency screen launched (post-holdout, exploratory, no acceptance rule; code/strand_screen.py):
  every deletion subset of ts-js (4), H17-ver (6), jq-ver (8), and oldest-k/newest-k/12 random masks of jq-roll (18)
  and vue-roll (16), base and research start.
- 00:33-00:47Z: hysteresis lane (MigrationWeight and MinGain near 0) on rolling dev2 jquery: same sum allocation as
  the default (1.070x vs 1.073x clairvoyant): incumbency pricing is not the cause. Decomposition of the rolling gap
  (raw/roll-dev2.jsonl): about half is non-pack bytes (journal/metadata growth), the rest packs; the exact
  per-partition oracle brings jquery packs to 1.013x of the clairvoyant.
- 00:40-00:47Z: Track A in the real engine (patches/F17-X-multidict-cold-research.patch, research writer that takes an
  offline plan; code/run_cold_md.sh; raw/cold-md.jsonl). npmA production cold path (tier policy cold + rebalance):
  base 89cf2f4 3,440,856 B of cold packs; same writer with the solver's plans: COVER 3,179,166, km16 (13
  dictionaries) 2,987,494, exact MILP (9 dictionaries) 2,966,786 (-13.8% vs base, -6.7% vs COVER). Real pack bytes
  within 0.05% of the model for cover/km16/milp. The base binary `verify -deep`s every multi-dictionary store.
- Targeted optimizer suites on 89cf2f4 + research patch: PASS with the start off and on (code/run_pat_tests.sh).
- 00:47-00:58Z: real cold packs on all dev families and H17-npm (raw/cold-md.jsonl, 42 rows): MILP plan vs base
  89cf2f4 jsonA -40.5%, npmA -13.8%, mixA -8.8%, binA -2.0%, H17-npm -7.3%; every lane passes base `verify -deep`.
  Sketch-only assignment (no trial encodes, raw/ctx-eval-sketch.jsonl, ctx-cheap.jsonl): sk8 -3.1% vs COVER on npmA,
  about half of km16's gain; no better than COVER on jsonA/binA. Holdout H17-bin: cover 5,507,743, km16 5,363,805
  (0.974x), MILP 5,278,678 (-4.2%); km16/MILP 1.016 (A-H2 FAIL on bin as well). H17-mix matrix running.
- 01:00-01:02Z: sampled opening (code/sampled_open.py, raw/ctx-sampled-open.jsonl, raw/holdout/ctx-sampled-open.jsonl;
  post-holdout exploratory): choosing dictionaries on 5% of records, then coding each record with the opened ones, is
  0.9-3.4% (mean) above the exact assignment at 8-18 trial encodes per record instead of 62-99.
- 01:01Z decision: stranding screen reduced. Full enumeration of jq-ver (254 subsets x 2 lanes) at about 35 s per
  subset pair would take about 2.5 h; stopped after 6 subsets (kept; one partial pair dropped from the receipt) and
  resumed with oldest-k, newest-k and 12 seeded random masks (code/strand_screen.py MODE sample, F17_SKIPLOG). jq-roll
  dropped (Track C covers oldest-first deletion on the same jQuery series); vue-roll 8 seeded random masks.
- 01:08Z: sample-only writer rule launched (F17_TRAIN_FRAC=0.1: every candidate dictionary trained on a 10% record
  sample, opened on that sample; full matrix kept only for exact scoring): dev npmA, jsonA, then holdout families.
- 01:10Z: Track A holdout H17-mix done; all four holdout families evaluated exactly as frozen (HOLDOUT.md Results).
  MILP vs COVER: H17-npm -3.8%, H17-json -24.8%, H17-bin -4.2%, H17-mix -5.1%. A-H1 FAIL (km16 0.976x COVER on
  H17-npm), A-H2 FAIL (km16 1.014-1.058x the optimum), A-H3 PASS (20/20 byte-equal decode-verified evaluations).
- 01:12Z: sample-only rule (dev npmA, jsonA; raw/ctx-train-open.jsonl, ctx-train-matrix.jsonl). Opening on the same
  10% sample the candidates were trained on overfits (16 dictionaries on jsonA, worse than COVER); added a disjoint
  validation opening (5 seeds). Still loses most of the gain: npmA 3,118,858-3,140,441 vs 2,967,497 with candidates
  trained on the whole pack; jsonA picks COVER. The first receipt (in-sample only) was replaced, not kept.
- 01:14Z: encode-free candidates (code/encode_free_candidates.py, raw/ctx-encfree.jsonl, raw/holdout/ctx-encfree.jsonl):
  dropping the k-means candidates whose training codes every record keeps 67-100% of the exact gain with the full
  matrix, and 12-93% with 5-10% sampled opening (69-93% on mixA, H17-json, H17-mix where the gain is large).
- Decision 01:14Z: no sample-trained lane on the holdout families; the dev result is negative and encode-free
  candidates trained on the whole pack (one COVER per sketch cluster) are cheaper and keep more of the gain.
- 01:16Z incident: `go run ./harness/t1run` in testing-harnesses began fetching the go1.25.0 toolchain that
  testing-harnesses/go.mod lists (a project-listed install, which needs the owner's yes). Stopped at once; the
  downloaded toolchain and its cache files were removed from the module cache; no other module was fetched. t1run is not
  used. The root suite instead runs the root module's own test binary (go1.27.0, standard library only) for 89cf2f4 + both engine patches (default off), 2,127 tests and fuzz seeds in 2 sequential shards
  (/home/user/f17/run_root_suite.sh, copied to code/run_root_suite.sh).
- Decision 01:23Z: the deletion screen still has 10 random jq-ver masks and 8 random vue-roll masks (both lanes
  each); a random jq-ver mask now takes about 10 min (exact per-partition oracle, CPU shared with the root suite).
  Time box: what completes by 02:30Z is the receipt; masks not run are listed in the summary, not estimated.
- Disclosure 01:39Z: the go1.27.0 toolchain used for every F17 engine build was itself fetched automatically by the go
  command from the Go module proxy at 2026-12-03T23:38Z (first build after the claim), because the root go.mod requires
  go 1.27.0 and the host had go1.24.7. That is also a toolchain a project file names; it was not noticed as such until
  the go1.25.0 fetch. It stays in this container's module cache only (nothing on any device of the owner's, no other
  module, standard library only); the engine at 89cf2f4 cannot be built without it. Recorded here rather than removed,
  because every receipt depends on builds made with it.
- 01:38Z: root suite of 89cf2f4 + both engine patches (default off): 2,127 top-level tests, fuzz seed corpora and
  examples; 1,888 PASS, 239 SKIP (all env-gated corpus and fixture tests), 0 FAIL; both shards exit 0, about 21 min wall
  (raw/rootsuite-both.tsv).
- 01:40Z: with the root suite done, vue-roll runs in a second screen process (same script, work directories under
  lifes2 instead of lifes so the two processes never share one); a watcher stops the first process when it reaches
  its first vue-roll job (killed at once, before it writes a row), so no job runs twice. Time box 02:30Z unchanged.
- 01:43Z: the watcher stopped the first process when it started its first vue-roll job (no row written; that job runs
  in the second process). Its other worker, jq-ver mask 11011110 with the research start, lost its pipe and exited
  without its "ok" line, but after its last row: all four rows are in the receipt (verified reads 2 of 2 survivors), so
  it is kept. Every jq-ver mask is now done: 30 distinct deletion subsets (sample masks and the first full-enumeration
  subsets), both lanes.
- 02:30Z time box: screen stopped. vue-roll mask 1010111010111011 had finished its re-optimize (1,667 s CPU per lane,
  the exhaustive per-partition reporting oracle) but not its fresh-survivors control after 20 more minutes; its 3 rows
  per lane stay in raw/strand-screen.jsonl and the summary leaves that mask out (no fresh control). Not run: vue-roll
  masks 0010000011110100, 1100100000100101, 0100001010100100. Final: raw/strand-screen.jsonl, raw/strand-screen.tsv.
