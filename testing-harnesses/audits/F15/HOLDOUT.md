# F15 holdout freeze (written 2026-12-03 ~09:40Z and committed in 4c8b0ac at 09:41:36Z, before any holdout input was opened)

Holdout inputs are the `split=holdout` rows of `raw/inputs_manifest.tsv` (fetched with the panel at 09:12Z,
SHA-256 per object, not read by any experiment so far): npmB (C, 1,024 objects, 16,587,833 B), jsonB
(C, 1,452, 32,693,603 B), binB (C, 28, 72,895,548 B), can-json (V, 4, 17,634,304 B), rollup-node
(V, 4, 9,995,072 B). They were chosen by family/history at panel design time, not after results.

## Candidate 1: cold pack dictionary by COVER with a trial admission rule (engine patch)
- Base binary: e8e86c5 (`go build`). Candidate: the patch in `patches/` as committed at the time of the
  holdout run (its SHA-256 is recorded with the receipts).
- Procedure (same as dev): build the `cdc` and `def-archive` lane stores with `TestF15Build`, then
  `code/cold_rebalance.sh` with each binary. Metrics: bytes of cold pack files, store allocation
  (st_blocks*512), `verify` result, rebalance wall time (noisy, reported only).
- Accept if every store verifies, no family/lane's cold pack bytes grow by more than 0.1%, and the
  holdout total shrinks. Report every cell in absolute bytes.

## Candidate 2: collection phrase library (CLIB, standalone research codec, format change)
- Collection holdouts (npmB, jsonB, binB): library trained on manifest quarters 1-3 (`F15_TRAIN=upto3`),
  quarter 4 coded (`F15_CODE=q4`), library 1 MiB (the size chosen on dev before holdout). Controls on the
  same coded set: no library (`F15_LIB=0`), and a self-trained 32 KiB COVER library on q4 itself (the
  pack-scope dictionary analogue).
- Versioned holdouts (can-json, rollup-node): versions 1-3 train, version 4 coded, libraries 1 MiB and
  16 MiB, same controls. Reported, no acceptance threshold (delta lanes are the engine's mechanism there).
- Every configuration decodes in a separate fresh process from only the serialized files, with every
  object's SHA-256 checked, 200 random single-block reads and damage refusal.
- Accept the out-of-sample claim if, on each collection holdout, records + library (one stored copy) at
  1 MiB trained on quarters 1-3 is smaller than the self-trained 32 KiB library on quarter 4.

Parameters selected on dev and not changed after this freeze: COVER k=1024, d=8; patch sample 256
records, 64 KiB per record, 4 MiB total; trial probe 16 KiB per record, 256 KiB total; CLIB block 64 KiB.

## Amendment (2026-12-03 ~10:00Z, after dev CLIB results, before any holdout input was opened)
Dev showed candidate 2's out-of-sample claim failing on all three dev collections, and a different
mechanism winning: a large dictionary trained at write time on the pack's own records (in-sample by
design, like the engine's pack dictionary). Added before the holdout run, disclosed as post-dev:

## Candidate 3: pack-scope large dictionary (format change: codec-7 semantics above 32 KiB)
- Each holdout family as one pack (all objects): CLIB with `F15_TRAIN=all F15_CODE=all`, libraries
  32 KiB and 1 MiB, one stored library copy charged; fresh-process decode as above.
- Accept if 1 MiB records + library is smaller than 32 KiB records + library on at least two of the three
  collection holdouts and no holdout family is more than 1% larger. Also reported: solid groups of 1 MiB
  (`group:1048576:cover` in the prime harness) as the access-amplification alternative.
