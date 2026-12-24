# F54: mixed-field numerical and structured data

**Verdict: adopt 0001 + 0002 (row records, codec 15 `packrow`); keep 0003 (text tables, codec 16) as a measured prototype, not a default.**
Pin research/next d1a28c22c (engine ca04c184). Stack, replayed with `git am` on the pin and byte-identical to the measured trees:
0001 row records (engine 1610e3d7) → 0002 plan cache (8c5068f1) → 0003 text tables (0cea4caf). One engine file, stdlib only.
All numbers come from this host (4 vCPU, go1.27.5); held-out sets were named in FROZEN.md before fetch (34404c48c, 7fe5dc5ae).

## What was missing
DF139 codes one numeric width per record; DF112/113 and DF135 see a table of mixed-width structs as bytes. LAS points, EPT,
shapefile points, SBET, FITS binary tables and similar are rows of fields with different widths and byte orders, so no column
was predicted. Dot's DF139-I2 lab wrappers reached ~47-49% on LiDAR at 1-1.6 s inference per object and asked for a native fenced codec;
0001 is that codec. No overlap with DF168-171.

## Candidates (zeros3.go sections 4b6, 4b7)
- **0001 row records:** stride by byte-repeat rate (all R ≤ 512, refine top 8), array gate, DP split of a row into fields of width
  1/2/4/8 and either byte order, each field column coded as a DF139 nx record or raw; at most 64 fields, one-kind rows rejected.
  Chosen only when smaller than the nx record. Store feature `packrow`; decode exact, bounded, fuzzed.
- **0002 plan cache:** 1024-entry FIFO keyed by sha256 of the record, shared by the planner's price and the pack writer. Same bytes.
- **0003 text tables:** delimited lines (`, \t ; |`) with a modal field count are transposed into columns and static-coded, `packtext`.
  Gate revised after held-out results (single trailing delimiter rejected, ≥1/32 saving over static); see STATE.md.

## Results: stored/logical per CDC record (raw/dev, raw/ho, raw/text)
| set | pin | candidate | xz-9e | shuffle+xz | note |
|---|---|---|---|---|---|
| dev LAS autzen / 4_1 / 4_6 | 0.383 / 0.319 / 0.306 | 0.204 / 0.170 / 0.163 | 0.360 / 0.302 / 0.291 | 0.251 / 0.210 / 0.203 | LASzip 0.161 on autzen |
| dev EPT / shp points / sbet | 0.285 / 0.482 / 0.096 | 0.127 / 0.274 / 0.088 | 0.253 / 0.533 / 0.084 | 0.207 / 0.489 / 0.108 | xz wins sbet |
| held-out LAS (4 files) | 0.096-0.411 | -34% to -43% | | | other writers than PDAL |
| held-out FITS Chandra / TESS / Kepler | 0.425 / 0.381 / 0.314 | 0.398 / 0.331 / 0.260 | 0.458 / 0.410 / 0.384 | 0.407 / 0.350 / 0.326 | |
| controls (image, PCD, SEG-Y, XML, DBF, ULog, roads, drc) | | ±0.0% | | | rows > 512 missed (SEG-Y) |
| text tables dev+held-out CSV | 0.10-0.37 | -6% to -35% | | | constituents-financials 0 |
External coders are lab oracles only (code/controls.py); xz-9e still beats rows on sbet, mb56, DBF and ULog.

## Results: whole stores over S3 (s3panel, put + online maintenance + quiet days + read-back; raw/e2e-final, final stack)
| family | alloc pin → cand | maint CPU | 1 MiB p95 | | family | alloc pin → cand | maint CPU | 1 MiB p95 |
|---|---|---|---|---|---|---|---|---|
| dev LAS | 7.51 → 4.44 MB (-41%) | +8% | -4% | | held-out LAS | 0.77 → 0.61 (-21%) | -7% | +2% |
| dev LAS versions | 2.77 → 1.97 (-29%) | +31% | +11% | | held-out FITS | 8.91 → 8.30 (-7%) | +31% | -10% |
| dev EPT | 1.53 → 0.87 (-43%) | -7% | +7% | | held-out CSV | 1.61 → 1.53 (-5%) | +33-64% | +56-80% |
| dev sbet / shp | -9% / -1% | +16% / +5% | +31% / +16% | | held-out controls | 0 | +5% | -2% |
| dev CSV | 3.43 → 3.16 (-8%) | +38-46% | +73-98% | | dev controls | -0.4% | +8-11% | ±10% |
Every object read back exact and `verify -deep` was clean on both arms; peak RSS within ±7%. Row decode 300-450 MB/s, text ~200 MB/s.
0002 cut maintenance CPU against 0001 alone (raw/e2e-plancache): FITS 8.8 → 7.5 s, sbet 2.75 → 2.15 s, LAS 4.9 → 4.2 s (pin 5.0, 1.9, 3.0-3.9).
Hypothesis 2 failed in part: encode CPU of held-out controls f3.sgy (+62%) and model.pcd (+34%) exceeded +15%; bytes unchanged.

## Compatibility (raw/compat/compat.txt)
The pin refuses a store holding row records ("requires the packrow feature"). The candidate reads and verifies pin stores;
`repack -recompress` copies existing static records as they are and keeps the pin's feature set, so old data is not recoded
(no write knob to switch rows off was added). Codecs 15/16 take no new version beyond the feature names.

## Checks (raw/tests)
125-test focused selection (DF139/DF135/DF23/DF72/DF116/DF44/DF102/DF110/B6/GF1/GF5/DF141/DF157/DF155/DF128/GF3/F54) passes in
normal and retire-all lanes; `-race` on ^TestF54 passes; FuzzF54RowDecode and FuzzF54TextDecode 60 s each clean; toc_check and
TestDF45ProducerIdentity pass. TestDF72ScreenMixtures/1 is a pre-existing flake (pin 3/200). No final DF gate, authority race,
broad race or full root run, per the prompt; 0003 fixed five fixture failures in the engine, not by changing tests.

## Rejected
Quick-ranked shapes (+5% bytes on LAS), rows before numbers (+0.7% on smrmsg), plane-block fallback (no gain), cross-column
predictors (3-5% oracle, not built), ULog demux (-30% oracle, needs a parser): see IDEAS.md.

## Path to production
Land 0001+0002 behind `packrow`, then run the fast and authority DF gates there. 0003 saves 5-8% on CSV stores at +33-64% maintenance
CPU and slower range reads; it needs numeric parsing of fields before it earns a default.
