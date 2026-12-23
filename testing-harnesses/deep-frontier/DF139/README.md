# DF139: numeric records, arrays of numbers stored by value and bit for bit
Baseline research/next 6a8f1808 (engine 09f279f0). Integrator of DF136-DF139 (integration and gates: last sections). Own engine: blob 4f76d619; published, combined: 93e4d6b1.
KB = 10^3 allocated bytes without the disposable plan cache. Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5.
**Outcome: pack codec 11 (feature `packnum`), on by default, chosen per record by price. No schema, container parser, option or approximation.**

## Where numeric data cost bytes
- Arrays rarely repeat byte strings, so DEFLATE and DF135's static columns leave a terrain grid at 0.52 / 0.46 of its size, ECG at 0.58 / 0.52, bfloat16 weights
  at 0.78. Pcodec, an external coder of single number columns, reaches 0.20, 0.33 and 0.67 on the same 64 KiB records (raw/records.txt).
- Much float data stays raw: maintenance rewrites a raw pack only for a 25% gain, which byte coders do not reach on it.
- Prediction from the previous frame or the same month a year before saves 17% of the residual bits on one of three climate families, 4% and nothing on the others, and
  needs a second chunk per read. Not built: records stay self-contained. Versions that share bytes are already shared by chunks and deltas.

## What was built (zeros3.go, section 4b5)
1. **The layout comes from the bytes**: width (1-8), alignment, byte order, lag (interleaved channels) and row distance are found by estimates on samples. 0.3 ms per
   64 KiB of text or opaque bytes, 1.5-3 ms where numbers are found. DEFLATE runs first and sets what has to be beaten.
2. **Bijections only**: integers as they are, floats in numeric order, or floats that are decimal fractions as integers plus a correction in last places, so NaN
   payloads, signed zeros and misread data return exactly. A common divisor is taken out. Predictors: a lag, Lorenzo on rows, second and third differences, means.
3. **Residuals in bins** (dynamic programming over quantile cuts; raw low bits), one table per channel or per size class of runs of 32: classes save 4-6% on signals.
4. Writers, the raw-pack sample, planner prices, repair, scrub, repack and tier moves know it. Cold LZRC packs take it where it is an eighth smaller.

## Results: files stored over S3, online maintenance, every object read back, `verify -deep` clean (raw/stores.txt)
**Second held-out set** (listed and committed before its fetch, one freeze, nothing changed after it; two interleaved runs per arm, equal):

| | logical KB | baseline | new | | maintenance CPU s |
|---|---|---|---|---|---|
| ptbdb ECG, int16 x 12 | 3686 | 3785 | 1589 | **-58%** | 0.5 to 1.5 |
| Cape terrain, int16 BE | 25934 | 4997 | 2953 | **-41%** | 5.0 to 6.7 |
| Qwen2.5 weights, bfloat16 | 40000 | 40145 | 27095 | **-32%** | 1.1 to 4.7 |
| Fashion-MNIST; LAS lidar; compressed HDF5; controls | 65446 | 54919 | 54915 | 0 | 6.8 to 7.8 |

**First held-out set** (first freeze): CIFAR images -30%, EEG -28%, MD trajectories -16%, MiniLM float32 -13%, SIFT vectors -11%, NIfTI -2%, Argo, ephemeris and controls 0.
SIFT showed a miss of the search (small integers stored as floats); with the fix it is -22% and the others are unchanged. That set counts as development data since.
Development: terrain -54%, speech -43%, ECG -37%, ocean -33%, vectors -29%, weights -12%, FITS 0. Growing netCDF file, 4 versions -49%; three fp16 checkpoints 0 at CPU 8.5 to 13.3 s.

**Reads** (fresh process, second set, raw/reads.txt): records that DEFLATE had left raw now cost a decode: CPU 2.0-2.8 times, 4 KiB p50 0.12 to 0.28 ms, 1 MiB 1.1 to
2.8 ms on Qwen. Where the baseline stored DEFLATE or static records: EEG and SIFT 0.75-0.9 times, development terrain level, Cape 1.5 times (long flat runs, which DEFLATE decodes fast).
A record decodes at 210-1600 MB/s, DEFLATE at 110-250.

## Tried and not kept
Cross-frame prediction (above); decimals with an exception list (corrections as a column are total and simpler); more than 4 size classes; tables for structs of mixed
widths; a decoder in one pass (the time is spread evenly over symbols, raw bits and prediction).

## Limits
- One host. Gains under 25% stay unused in packs that hold nothing else (FITS, fp16, ephemeris): the rewrite rule of DF72, unchanged. Its search still costs CPU there.
- Old packs change only when maintenance rewrites them. Records of 4 KiB and less, rows of mixed types (LAS) and data already compressed in its container gain nothing.
- The search is the encoder's: a better one needs no format change.

## Integration of DF136, DF137 and DF138
- DF136 (edited sources), DF138 (joint edit histories, `ZH1`, `jhist1`) and DF137 (two-level pack references, codecs 12-14, `packref2`) are merged whole; nothing was dropped.
  Real overlaps were codec predicates (`packSelfCoded`, `isRelRecord`), the fence of a published pack, and the feature lists. Source map, producer sums and docs are regenerated.
- Two repairs on the combined tree: a record a joint rewrite would code alone reuses its numeric payload too (`priorAlone`), and TestDF125OverlappedReads, which began to skip because its
  largest version joined a block, keeps a plain delta. DF133's life cycle and `dfPackDeflate` fixtures switch numeric records off. No assertion changed.
- TestDF139CombinedForms: all four forms in one store, over transfer, refusal by a peer without them, retirement of bases, replanning, repack and the cold tier.
- Sizes of eleven numeric families on the combined engine equal DF139's alone within 0.5% (raw/stores.txt). DF136-DF138's own corpora were not measured again on it.
- Maintenance CPU adds up: DF137 +9%, DF138 +5%, numbers as above. A store upgraded once writes `packnum`, `packref2` and `jhist1`, and older builds refuse it.

## Final gates
On e89bcfb4, engine 93e4d6b1, once each, in this order (raw/gate.txt): `scripts/validate.sh fast` exit 0, 244 s, 2285 pass; `scripts/validate.sh authority` exit 0, 1160 s, 2543 and 114 pass.
0 failures, 0 unexpected skips. The commit after it holds only this report.

## Tests and commands
zeros3_df139_test.go: every shape on every kind of bits, the search, damage, life cycle (repair, repack, tiers, dense cold tier), a decoder fuzz target (40 s clean). Records written on
amd64 decode the same under 386 and 386 soft-float. Focused suites on the combined tree in both modes: 0 failures (raw/suites.txt).
code/devset.sh, mkcorp.py, heldout.md, mkheld.py; coll.sh BIN SET FAMILY and sumcoll.py; df139read_test.go.txt and sumrd.py; reclab.go.txt (needs 4b3 and 4b5 extracted).
Read: Pcodec (arXiv 2502.06112), fpzip's pcencoder, perf-book 2, 9.1, 10.2.
