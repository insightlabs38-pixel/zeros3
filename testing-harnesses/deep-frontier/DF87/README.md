# DF87: verification and integrity execution frontier

Baseline research/next 1e8387833. Evidence: raw/ (code/ab.sh + absum.py, code/remote.sh; lab harness
code/zeros3_df87lab_test.go.txt, tag df87lab). Development stores: hist, py, small. Held out: histc, pyc, many.

**Problem.** The deep verify whole-object pass re-read every chunk once per referencing manifest, so it scaled
with logical bytes. hist re-read 225 MB for 80 MB of chunks; on LZRC it cost 2.7 CPU-s against 1.0 for
the scan. Deep body proofs used a 2 MiB scan context and re-decoded each windowed base ~3x (hist-a: 536 MB
read for 72 MB). At 120k objects the representation pass made one failed open per manifest.

**Change 1: planned whole-object pass (verifyWholeObjects).**
- Plan from metadata only: union-find groups of manifests that share chunks, ordered by the physical
  position of their first chunk. Each group's members advance in lockstep by logical offset.
- Belady's MIN over the known reference sequence keeps decoded chunks for their next use, within
  verifyWholeReuseBudget (64 MiB, at most 1/8 of a memory limit; peaks 2-12 MB). Every read is fresh, checked
  by casReadH, and folded into each member's SHA-256; nothing outlives the pass, and every reference
  planned on a failed read reports it.
- Readers run up to 2*workers reads ahead; hashers are sharded by member. The hook fires once per manifest
  before any read. Messages, kinds and uuid order are unchanged.
- Offloaded packs: the plan posts its next reads as page runs within a third of the remote cache (read-ahead,
  under remoteReadahead). Deep verify returns once the fills it started settle (remoteFills).

**Change 2: deep body proofs (verifyBodiesDeep).**
- Bodies run in parallel (at most half the workers windowed) and are visited by first base, each with the
  publication proof's window and frame caches (authCtx.sizeForProof). A pass-scoped authPiecePool (32 MiB
  LRU) holds chunks read and verified in this pass and replaces each context's piece cache.
- Change 3: verifyRepresentationsDeep lists the roots directory once (falls back to per-manifest opens).

**Results** (raw/ab-final.summary.txt: DF87/base, medians of 5 rotated runs; A/A CPU and wall 0.95-1.05;
issue digests equal). CPU/wall:
- Held out: histc 0.75x/0.72x (reads 0.70x); histc-l (LZRC) 0.69x/0.66x; pyc 0.96x/0.55x; pyc-l 0.83x/0.43x;
  many (120k objects) 0.86x/0.89x; small 1.01x/1.00x.
- Authority stores: histc-a 0.29x/0.12x (580 -> 47 MB read); pyc-a 0.71x/0.44x; py-a 0.52x/0.35x.
- Remote, 80 ms/1 Gbit (raw/remote.jsonl): 8 MiB caches 4.76 -> 4.53 s wall, user 4.3 -> 2.5 s, GET bytes
  52 -> 36 MB, GETs 190 -> 227; default caches 1.91 -> 1.47 s, GETs and bytes equal.
- Costs: peak memory +5-9 MiB on plain stores; on authority stores +21-69 MiB (pool and parallel bodies:
  pyc-a 42 -> 111 MiB). A memory limit shrinks both budgets and serializes windowed bodies.

**Proof obligations kept.** Every multi-chunk object is still re-read and hashed whole. A kept chunk is
bytes this pass read and verified, never a serving, memo, locator, plan-cache or page-cache verdict. Copies
are proved separately, and fault-injection points and the scan are unchanged. Equivalence tests
(zeros3_df87_test.go) compare with a verbatim serial incumbent across logical and physical damage, budgets
0/300 KiB/64 MiB and workers 1-4, in every layout. Bodies are compared under base-chunk and base-record damage.

**Interfaces and DF86.** New: wholePlan/planWhole/runWhole/wholePrefetch, verifyReuseBudget, authPiecePool,
authCtx.vp, sizeForProof, scanInOrder, verifyBodyIn, remoteFills; authProveWithOutput refactored (same behaviour),
remoteStore.prefetch counts fills. No sync code; research/df86 merges cleanly. DF86 regenerates the source map.

**Tests.** DF87 tests pass native and ZEROS3_G1_RETIRE_ALL=1; targeted race (DF87, DF80Readahead, DF55, P4)
is clean. 217 verify-path tests (raw/regression.txt) pass natively; retire-all failures equal the baseline's.
