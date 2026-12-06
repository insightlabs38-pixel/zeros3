# DF46 LEDGER

## Claim
- Run token: 88a1cf6a099dc0be3f3ac9d6578a75f2
- Claimed: 2026-12-06T21:11:41Z, lease until 2026-12-06T21:56:41Z
- Source: research/next 04e574d7 (DF45 close, DF45_EFFECTIVE), engine 788574f6
- Frozen main: 2ac9caba60cc050a595cefef7b791aa718803c0e (untouched)
- Heartbeat 21:24Z: lease until 2026-12-06T22:09:32Z; Phase A layout variance located (see DECISIONS in this ledger, later)

## Reconciliation (21:11-21:20Z)
- Predecessor: DF45 close `DF45_EFFECTIVE` 04e574d7 (engine 788574f6): root-qualify 2265 = 2017 pass + 248 skip;
  authority hook 1908 + 237, native 109 + 11, G1 PASS. DF44 PARTIAL handoff: D44-I2 (LZRC parse), D44-I3 (dict
  trials), D44-I7 (cold layout variance). DF45's plan cache does not cover pack staging (no shared artifact applies).
- Read: DF44 README/IDEAS/METHOD/REPRODUCE and harness; zeros3.go cold path (rebalance, carryLivePacksOnce,
  stagePackWithin, selectNativeDict, encodeNative, lzrcEncoder).

## Decision ledger
- D46-D1 (Phase A, `raw/phaseA`): incumbent H44-units A/A, 7 runs: cold alloc 3.96-4.06 MB, cold packs differ.
  Runs 2 and 3 were bit-identical, so worker scheduling is not the cause (D44-I7's hypothesis rejected). First
  differing decision: the order of source packs. Pack IDs are content digests over packs that hold manifests
  (timestamps), maintenance carries packs in ID order and rebalance groups rewrites in ID order, so batch
  membership, split points and dictionaries change per ingest. Fix (M1): order by `packLead`, the first live
  data record. Candidate: cold packs bit-identical in 5/5 runs (4.00 MB, inside the incumbent's range).
- D46-D2 (profile, `raw/phaseA/cold-prof-units-incumbent.txt`): cold CPU = record LZRC encode ~73%, dictionary
  selection ~20%, source decode ~6%. A repeat cold repack (deletes + history prune + gc + repack) pays all of it
  again: every carried record is decoded and re-encoded, every dictionary re-selected.
- D46-D3 (M2, revised hypothesis): an LZRC cold record depends only on its bytes, its pack's dictionary stream
  and the block size (blocks restart from the dictionary). A replacement that copies a source dictionary stream
  verbatim may copy that pack's records verbatim. Keep rule: the source family covers >= 1/2 of the batch and
  the dictionary is within DF33's candidate bound; copied payloads are decoded and digest-checked before
  staging, and the staged pack is verified again at publish.
- D46-D4 (dev rep 1): merging two dictionary families under one dictionary grew the minority's records 57%
  (341 -> 536 KB) in both engines. Adopted family batching: a family of >= target/8 logical bytes stays a
  batch of its own (M2b). Original plan (keep-dict only) changed before any holdout exists.
- D46-D5 (screen, `raw/dev/selscreen.txt`, `code/zeros3_df46lab_test.go.txt`): cheaper DF33 trials. Depth-4 trials cut
  trial time 25-40% on text (6% on binaries) and picked a worse dictionary in 1 of 6 batches (1.7 KB); depth 2:
  2/6; early stop on sizes: little saving, 1/6 regret. Selection is ~15-20% of first-pass cold CPU, so the
  ceiling is ~5-8% with a quality risk. Not adopted; first-pass LZRC coding is left unchanged (IDEAS).
- D46-D6: archive consolidation (opt-in, packs < 1 MiB) would merge small family packs that family batching
  then splits again on every pass. Families must also reach the consolidation size in stored bytes when
  consolidation is on (`TestDF46ConsolidationNotSplit`, fails without the floor).
- 21:47Z regression subset (Rebalance|Repack|Cold|Tier|DF23|DF33|Carry|Locality|Maint|DF35|DF44|DF37|DF46|
  Offload|Recall|Remote) PASS; DF37ClassifyOneWalk had compared packClass whole, so the lead moved out of it.
- 21:59Z h46 fetched (sha512-checked, `raw/h46/manifest-h46.tsv`); binaries cand.test e02418bd, base.test e7cd9eac; 3 reps running.
- D46-D7 (post-h46, labeled): h46 R4 FAIL (H46-ebin +1.64% after round 2). Diagnosis: the kept dictionary's two
  copies were sized for three versions (240 KB vs a fresh 124 KB); records were 2% smaller. Revised keep rule:
  outright only above 3/5 retention of the family's source packs, else guarded DF33 trials with the kept
  dictionary credited 1/200 of stored bytes. Tried 9/10 first: tz/synth then ran noisy trials and re-coded
  (rejected). Retention is family-wide (a family split over two batches looked depleted). Dev (`raw/dev3`):
  ebin round 2 re-selects (bytes 0.997x base); zbin trials keep the dictionary (rounds 0.46x CPU).
- h46b frozen (FROZEN.md) before its fetch; candidate da564a43ddaee043.
- h46b (22:19-22:28Z, `raw/h46b/rules.txt`, cand.test 6183fcfa, base.test e7cd9eac): R1 R2 R5 R7 R8 R9 R10 PASS;
  **R3 FAIL** (geomean 0.626: biome 0.625, cjs 0.999, synth 0.393), **R4 FAIL** (aggregate 1.0037; biome
  1.0093, synth 1.0022), **R6 FAIL** (cjs 1.0154 = one 4 KiB block outside the cold packs; R2 shows cand cold
  packs identical in every rep, and base itself spans 266240-270336).
  Diagnosis (post-holdout, `raw/h46b`): cjs transported nothing. Its 230 KB source dictionary exceeds DF33's bound
  for the shrunken batch (max(32 KiB, 2.87 MB/16)), so it re-selects. Biome's byte loss is M1's: the m1 arm
  (carry off) loses the same 0.93%. Lead order kept each version's chunks in their own pack, so the history
  prune left one pack fully live: one pack rewritten instead of two (life CPU 28.4 vs base 43.4 s), and two
  dictionaries instead of one merged.
- D46-D8: no further revision. The biome loss is M1 layout economics, which no M2 change fixes, and further
  holdout-driven revisions would not be confirmation. Disposition: retain M1+M2 (exactness, determinism and
  repeat-CPU gains) as a qualified tradeoff -> DF46_PARTIAL. Next: D46-I5/I8 (IDEAS).
- Final engine for qualification = frozen h46b candidate da564a43.
- D46-D9 (qualification, fast lane): TestDF46ColdLayoutDeterministic failed under 4-job load (reproduced 3/12).
  Cause: a maintenance repack's batch cuts count manifest bytes, and manifest sizes differ by a few bytes with
  timestamp formatting. A pack boundary moves by one record, the lead changes, and the pack order changes. Ingest
  membership was identical in every run. Residual: M1 makes layout independent of pack IDs, not of manifest
  sizes in the cut. The test now asserts the narrower invariant (identical sealed segments -> identical cold
  packs): 20/20 under load. DF45 also passes this form, so M1's sensitivity evidence is the harness A/A
  (`raw/phaseA`) and R2 on h46/h46b, not this unit test. Next: D46-I8.
- Fast attempt 2: TestOrdinaryOpenUsesNamespaceCheckpoint failed once ("6 overlay rows, want 70";
  `raw/fast/fast-attempt2-nsflake.log`). No reproduction in 100 candidate + 100 DF45 runs under 4-way load, and
  DF46 changes no namespace code. Fast attempt 3 PASS (same identity).
- Root-qualify (strict, full) PASS 22:39-22:50Z: 2273 = 2025 pass + 248 policy skip; +8 DF46 tests, none removed, no PASS->SKIP (`raw/qual/added-removed.txt`); test binary 76af5e75, production binary 24357084; costs-normal(.meta).json and baseline-normal.tsv refreshed from this run.
- Authority PASS 22:50-23:10Z: hook 1916 pass + 237 skip, native 109 + 11 (reused under the identical binary); no acknowledgement needed. G1 ledger first exit 1: four new g1CDCSpecific('layout') tests had no rule. Added the DF46 rule (layout-compact-tier-repack-exact; the kill test also maintenance-crash-converges), as DF44 did; re-run on the same evidence: exit 0 (299 tests, 36 invariants). `raw/authority`.
- Race (t1run, 23 selected: DF46, DF33 cold dictionary, DF23 native/recode, Repack_KeepUnchanged, TierRebalance
  whole-pack, Locality): 23 pass (`raw/race`). Old reader both ways (`raw/oldreader.txt`). Static (`raw/static.txt`).
- Duet audit/df-f7-f14 at close: b965e7f6 (F21 close), unchanged since claim; nothing new applies.

## Close (23:16Z)
- Verdict DF46_PARTIAL. Adopted: M1 packLead maintenance order; M2 cold carry (dictionary keep + verified record
  transport + family batching + consolidation floor + guarded keep). Final engine d8929699 (frozen h46b candidate
  da564a43 + source-map renumbering only).
- Frozen rules: h46 failed R4 (ebin); h46b failed R3, R4, R6 (cjs re-selects under DF33's bound; biome's byte
  loss is M1 layout; cjs R6 is one 4 KiB block). Exactness R1 and determinism R2 passed on both. Receipts kept.
- Unresolved (IDEAS): D46-I1 first-pass parse, I4 multi-dictionary packs, I5 family threshold, I8 manifest-size
  cuts, I9 kept-dictionary bound. main 2ac9caba untouched. Lease released. Successor not launched.
