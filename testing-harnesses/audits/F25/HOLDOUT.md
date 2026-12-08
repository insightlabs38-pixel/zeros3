# F25 holdout rules (frozen before any holdout data is fetched)

Frozen at commit time of this file; no holdout byte had been fetched. Dev families (d-*) were used for design and tuning.
Holdout families are other npm collections, named by no earlier audit on audit/df-f7-f14 or research/next (git grep):
- h-vuesfc: @vue/compiler-sfc, stable 3.4.x, every 4th version, last 8; files under dist/ of at least 8 KiB.
- h-vuecore: @vue/runtime-core, stable 3.3.x, every version, last 8; files under dist/ of at least 8 KiB.
- h-typebox: @sinclair/typebox, stable 0.32.x, every 4th version, last 8; every file of at least 4 KiB.
- h-spdx: spdx-license-list release tarballs, stable 6.x, every version, last 8 (one key, tgz family).
Versions are chosen by code/fetch25.py pick() from the registry listing at fetch time and recorded in raw/holdout/.
Every wire file is checked against the registry sha512 integrity.

Frozen lab configuration (no retuning after holdout fetch): source 8d660e0d, lab harness code/zeros3_f25lab_test.go.txt
as committed with this file, stages ogc, policy deep, F25_XL=1, F25_XLW=1024, F25_XLH_L=16,256,1024.
Candidate F25-I001 ("XLH-T"): per engine delta frame, the encoder keeps the smaller of the engine payload and the hybrid
frame (engine pure copies of at least L bytes as operations, every other byte as one LZRC stream primed with the merged
copy-source base ranges widened by 1 KiB), L in {16, 256, 1024}, descriptor bytes charged.
Primary metric: summed delta frame payload, engine vs candidate_T (F25XLB). Secondary: share of the store's pack payload,
decode and encode CPU of the hybrid frames vs engine program decode, dictionary bytes read vs engine copy reads.
Predeclared success: candidate_T at least 5% below engine on at least 2 of the 4 families, every read exact, verify -deep
ok. A family whose deep store holds no delta records counts as not supporting. Repetitions: 3 runs per family, family
order rotated per round (interleaved); sizes must be identical across runs, times reported as median and range.

## Addendum A (frozen before the holdout runs it governs)
Written after the F25-I001 holdout runs (raw/holdout/) and before any record-group run on holdout. Disclosure: the
deep holdout stores have been dissected (sizes by role), so the holdout is no longer blind to store shape.
Candidate F25-I002: the existing opt-in record groups (ZEROS3_RECORD_GROUPS=1) under the deep policy, same lab binary
family and stages ogc; no other change. Metric: physical bytes = pack record bytes + bodies allocation + journal
allocation (plan-cache excluded: a disposable cache, reported separately). Baseline: the same runs without the variable.
Predeclared success: at least 5% fewer physical bytes on at least 2 of the 4 families, every read exact, verify -deep
ok. 3 rounds, baseline and candidate interleaved per family, family order rotated per round.

## Addendum B (frozen before the holdout runs it governs)
Written after addendum A's runs; no component has been built from holdout data. Candidate F25-I003: the deep (no record
groups) holdout dumps' root contents, each coded by the engine's LZRC primed with one component (code/comp, chunks of
average 128 B shared by at least 2 roots, no cap), the component charged once LZRC-coded (TestF25Comp, lab53k).
Baseline: the same stores' engine root record bytes (pin + cdc roles, F25ROW, raw/holdout/h-*.base.r1.txt).
Predeclared success: component total at least 5% below the baseline on at least 2 of the 3 text families (spdx is
excluded: gzip members). Sizes are deterministic (one run, checked by a second run).
