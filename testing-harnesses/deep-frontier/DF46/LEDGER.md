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
