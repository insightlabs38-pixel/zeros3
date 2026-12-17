# DF49 LEDGER

## Claim
- Run token: d8beaaafe6668f0061c17e8efcecf270 (32 hex, expansion checked before the claim commit)
- Claimed: 2026-12-07T05:20:23Z, lease until 06:05:23Z (claim 441483e3, verified on the remote); heartbeats
  every 10-15 min with the same token.
- Source: research/next 3ab035dd (DF48 close, DF48_PARTIAL), engine `zeros3.go` 2c18b77d. Toolchain go1.27.0
  (go.mod). Host: 4 vCPU, 15 GiB, 60 GiB scratch.
- Frozen main 2ac9caba60cc050a595cefef7b791aa718803c0e untouched. Audit branches read only: audit/df-f7-f14 at
  b965e7f6 (F21 close; no later Duet commit at claim), audit/dot 7364452a.

## Reconciliation
- DF48 closed PARTIAL: mark memo (scheduled passes reuse verified closures, 1/8 re-read per mark), lean analysis,
  gate inputs; h48 R6 (resident heap +75 MiB at 100k) failed; compact memo h48b rejected. The DF45-48 HANDOFF row
  for DF48 says "compact arena" and "~200 B per manifest after the compact layout": that describes the rejected
  h48b, not the live engine (README/LEDGER are right: the live memo is the plain map, ~415 B per manifest).
- DF48 strict normal 2286 = 2038 + 248 skip; authority hook 1929 + 237, native 109 + 11; G1 PASS.
- Open items carried: D48-I1 (O(changes) mark), D48-I2 (incremental pack usage), D43-I5/I6, D48-I5/D43-I8
  (streaming protected set), D48-I3 (precise purge), D48-I6/I7.

## Phase A (DF48 engine, `raw/phaseA`)
- 200k x 1 KiB (segments), scheduled passes with the memo: no-op 0.80-0.93 s CPU, 223 MiB allocated; 1/1000,
  1/100 and 1/10 changed cost 0.91, 1.01, 1.18 s: flat in the change count (`df48-reuse-200k.tsv`).
- No-op CPU profile (`df48-noop-200k-cpu.txt`): the fresh 1/8 slice's reads 24%; merge 30% (string maps of
  manifest UUIDs, memo keep, authority/representation observe); pack usage 11%; chunk checks 6%; the rest GC and
  enumeration. The mark enumerates every root and rebuilds every table each pass whatever changed.
- Attribution of the principal residual: enumeration + merge + per-pass tables (the memo removed decoding, not
  enumeration). Its premise: a pass learns what is live only by visiting every root.

## Decision ledger
- D49-D1 (adopted, native): incremental live graph. Root delta from a namespace key log (two choke points,
  objSetCK/histSetCK) against the previous mark's immutable capture; exact refcounts per manifest, chunk and
  manifest UUID; closures read only when a manifest count crosses zero (content-addressed, so a subtraction
  removes exactly what was added); transient roots (frames after T0, multipart parts) per mark; any irregularity
  falls back to the full scan in the same pass. Replaces the DF48 memo for admitted stores (no authority bodies,
  no representation roots, no placement observer); the memo still serves the others.
- D49-D2 (adopted): the DF48 damage boundary is kept, not widened: each mark re-reads one rotation slice of the
  live manifests (now also an audit: every closure chunk must be counted) and one slice of the namespace
  generation's pages (bypassing the page cache); journal and snapshots are read every mark; newly live and loose
  chunks are checked every mark, all chunks after any pack left the locator.
- D49-D3 (adopted): incremental pack usage. Per-pack live counts kept with the locator snapshot and transient
  set they describe; a pass re-counts the digests whose graph count crossed zero (parity sets), old and new
  transient digests and the records of new in-memory locator levels; full walk after retirement, persisted
  levels, pack table changes, rebuilds or more than max(4096, live/4) digests. Usage only plans condemnation.
- D49-D4 (adopted after Phase B): explicit passes audit. First version rebuilt the graph on every explicit pass
  (full scan + builder): explicit CPU +20% at 200k (1719 vs 1399 ms) and the next pass paid a full usage walk.
  Now an explicit pass marks by the full scan as before, advances the graph by its delta without its own reads
  and requires equality with the scan (else drops it); 200k explicit 1627/1632/1980/3912 ms vs memo
  1399/1623/2244/4049 (dev, one run each); the pass after it stays incremental (127 vs 250-336 ms).
- D49-D5 (adopted): snapshot deletion subtracts the snapshot's kept roots (digest + UUID, <= 2^18 roots per
  graph, 64 B each) instead of rebuilding; deleting an unkept or changed snapshot rebuilds. Dev tiny 150k: the
  deletion epoch 0.39x the memo arm (was a rebuild, 2.0x at 30k).
- D49-D6 (adopted): 8-slot per-worker pack handle cache (was one file): graph reads in digest order reopened a pack
  per record (bulk-rewrite profile: 28% of the pass in open()). Shared by every maintenance reader.
- Harness finding: snapshot prefixes are directory prefixes (`captureSnapshotEntries` appends "/"); the DF48 h48
  harness's snapshot ("k00") was therefore empty, so h48 exercised no snapshot roots. h49 snapshots p0/ (1/16).
- R2 finding: bytes_reclaimed differs run to run at identical decisions (the incumbent against itself, same seed:
  48350339 vs 48350357 at media epoch 12); h49 R2 compares decisions exactly, bytes within 0.001% or 4 KiB.

## Phase B measurements (dev; `raw/phaseB`)
- 200k x 1 KiB, scheduled passes, graph vs memo (same binary, `GRAPH=0`), CPU ms: noop 93 vs 811; 1/1000 115 vs
  843; 1/100 184 vs 1152; 1/10 833 vs 1230; 1/1 (log overflow -> rebuild) 4451 vs 3710; noop after the rewrite
  709 vs 3518 (the memo is over its 64 MiB budget there); del-1/100 508 vs 3392. Allocation noop 42 vs 223 MiB;
  heap after a pass 95 vs 134 MiB (graph ~33 MiB).
- Low-change pass composition (profiles, 200k): rotation reads 55-75% (25k manifests read, hashed, decoded),
  graphMark ~20%, usage delta small. The kept DF48 damage bound is now the dominant cost (D49-I3).
- h49 dev calibration (seed 4981, one rep): see FROZEN.md.

## Mutants (`code/mutants.py`, `raw/mutants-pre-freeze.txt`)
- M1-M9, M7b, M13, M14 KILLED. M10-M12 (usage) survived the first run: the test stores kept small objects in the
  journal/open segment, so incremental usage had nothing to compare. TestDF49UsageFollowsFlips (sealed packs,
  delete + prune with unchanged locator levels) now kills M11 and M12. M10 (ignore new in-memory level records)
  still survives: writes dedupe against existing chunks, and carry/tier moves retire packs (full walk), so no
  reachable test case adds a primary without a flip; the level redo is kept as a conservative guard.
- Final tree (`raw/mutants.txt`, `raw/mutants-detail.txt`): 15 of 16 KILLED (M11/M12 by "5 incremental pack usages
  differed from the full walk"), M10 SURVIVED as above; unmutated PASS.

## Confirmation h49 (frozen at 967ae481 before any run; `raw/h49`)
- R1-R10 PASS (`raw/h49/rules.txt`). Low-change scheduled CPU cand/base: tiny 0.335, history 0.413, media 0.704
  (geomean 0.460); allocation 0.380 / 0.424 / 0.616; all scheduled passes 0.604 / 0.542 / 0.906; heavy 1.073 /
  0.781 / 1.151; explicit 0.99 / 1.07 / 0.99; heap max 344 vs 376, 95 vs 100, 42 vs 60 MiB. Decisions identical;
  the graph equalled the from-scratch oracle after each of the 135 candidate passes.
- Per-epoch medians (tiny / history): quiet 0.26-0.31 / 0.29-0.36; restart 0.94 / 0.97; snapshot delete 0.47 /
  0.41; 35% rewrite 1.38 / 0.82; explicit epoch 4 1.22 / 1.34, epoch 11 0.80 / 0.89. Media (10k) is small enough
  that fixed pass costs dominate (quiet epoch 2: 36 vs 41 ms).

## Scale sweep (`raw/sweep`, one run per arm, dev engine = frozen engine; the memo arm is GRAPH=0 of the
## same binary)
- Scheduled no-op CPU, graph vs memo: 10k 4.4 vs 28 ms; 100k 48 vs 315; 200k 93 vs 811; 1M 622 vs 9675-10716
  (the 64 MiB memo covers a fraction of 1M manifests). 1% change: 10k 12 vs 31; 100k 88 vs 338; 1M 910 vs 9896.
  10% change: 100k 229 vs 369; 1M 6740 vs 14140.
- 100% rewrite: 100k by delta 1832 vs 1395 (1.31); 200k rebuild 4451 vs 3710; 1M rebuild 38.0 vs 32.0 s with a
  heap peak of 706 vs 368 MiB (the graph of ~2M live manifests, 384 MiB, plus the builder). After it: 1M no-op
  6.2 vs 29.1 s, 1% delete 12.9 vs 30.2 s.
- Graph memory (`graph_bytes`): 157 MiB at 1M single-chunk objects, 384 MiB at ~2M live manifests.
- Loose 8 KiB files (100k): no-op 1155-1248 vs 1246-1418 ms (both stat every live loose chunk each pass;
  D49-I6), after a rewrite 2435 vs 3988 ms.

## Qualification (final engine; the frozen engine differs only by renumbered source-map comments)
- Fast PASS (`raw/fast/fast.log`; the source map needed renumbering after the engine grew: 50 entries, numbers only).
- Targeted race (`raw/race*`): 128 selected (DF49, DF48, FB03, B4, DF27, DF41, DF43, verify, reachability, prune).
  Attempt 1: 124 pass, 3 skip, 1 fail, TestFB03_IdleStoreRunsNoMark ("the failed PUT left no loose chunk"): a
  scheduled pass started inside the test's fault window, its journal seal took the injected EIO, and it reclaimed
  the failed PUT's 82,273 B (3 chunks + 1 manifest) before the fixture counted files. Contention runs: DF49 1/90,
  DF48 0/90. Fixed in the test only: the fixture holds maintMu across the faulted PUT and its count (0/270 after).
  Attempt 2: 124 pass, 3 skip, 1 fail, TestB4InFlightPutAcrossPass/before-mark=true ("G1 returned while an
  operation older than the mark was running"), a pre-existing flake (same contention: DF48 11/120, DF49 7/120;
  the check reads a flag set only after PutObject returns); not changed. Attempt 3: 125 pass, 3 skip, 0 fail (t1run
  reused 124 results of attempt 2 at identical identity and ran the rest fresh). `raw/flakes/b4-inflight.txt`.
- Root-qualify attempt 1 (`raw/qual-attempt1`, test binary before the g1CDCSpecific lines): strict PASS 2295 =
  2047 + 248. Rerun at the final test binary 2a9669e0 (`raw/qual-attempt2`): 2046 + 248 + 1 fail,
  TestP3_RealKillDuringMaintenance/repack "only 3 of 24 runs were killed in flight": its calibration run took
  1.043 s under the 4-job lane (typical 0.11-0.32 s), so the kills landed after completion; every survival check
  passed. A known load-sensitive calibration (DF37). DF48 and DF49 binaries alike (`raw/p3`: isolated and 4x
  loaded, 5-24 vs 7-24 kills, 0 failures). Acknowledged `prior-failure` (`raw/ack-qual.tsv`); resume 1 PASS
  (`raw/qual`): 2295 = 2047 pass + 248 policy skip; +9 DF49 tests, none removed, no PASS->non-pass
  (`raw/qual/added-removed.txt`). costs-normal(.meta).json and baseline-normal.tsv refreshed from it.
- Authority attempt 1 (`raw/authority-attempt1`): native lane 109 + 11 PASS; hook lane 1929 + 237 + 9 fail, the 9
  DF49 tests: under ZEROS3_G1_RETIRE_ALL every manifest has an authority body, so the graph is never admitted and
  their "delta" expectations cannot hold. They now declare g1CDCSpecific(t, "cdcbaseline") (they run
  CDC-authoritative under the hook, as their premise requires) with a g1_ledger rule (gc-counts-components,
  damage-fails-closed). TestDF49GraphRebuildsOnBrokenPremise asserts that an authority body drops the graph.
- Authority attempt 2 at 2a9669e0 (`raw/authority-attempt2`): native 109 + 11 PASS; hook 1937 + 237 + 1 fail,
  TestFB03_ConcurrentSinksLinearizable ("not readable outside the retired packs"), the DF40-DF48 hook-only flake.
  Under ZEROS3_G1_RETIRE_ALL: DF48 test binary 17/40, DF49 16/40; normal 0/40 (`raw/fb03`). Acknowledged
  `prior-failure` (`raw/ack-authority.tsv`); resume 1 PASS (`raw/authority`): hook 1938 + 237, native 109 + 11.
  G1 ledger exit 0: 314 CDC-specific tests, 36 invariants (`raw/authority/g1-ledger.txt`, both lanes' evidence).
- Static (`raw/static.txt`): gofmt, go vet, stdlib-only imports (0 non-stdlib, no cgo, go.mod 0 requires),
  CGO_ENABLED=0 -trimpath build, reproducible build 22e75c4a, source map 54 entries, identity of the DF49 range.
- Targeted race at the final source (`raw/race-final`): 128 fresh, 125 pass + 3 skip, 0 fail.
- Since the freeze (967ae481): zeros3.go changed only in source-map comments (20204b28); tests gained the FB03 idle
  fixture lock (841596d0) and the 9 g1CDCSpecific lines (a1bc0116); g1_ledger.py one DF49 rule. Final zeros3.go
  125c8761..., zeros3_df49_test.go d070f412..., test binary 2a9669e0, build (CGO_ENABLED=0 -trimpath) 34c48074.
- Audit branches at close (read only): audit/df-f7-f14 0ce35504 (F22 COMPLETE ed606ae9, F23 active; F22-005/006
  ask for a DF49 recheck, see HANDOFF), audit/dot 4abd2fab (compression/translation economics, not maintenance);
  nothing imported. main 2ac9caba untouched.

## Disposition
- **DF49_PARTIAL** (README). Adopted D49-D1..D6. Open: D49-I1 (authority/representation stores), D49-I3/I6
  (owner decision on the damage bound), D49-I4/I7 (bulk rewrite), D49-I2, D49-I5. No successor launched.
