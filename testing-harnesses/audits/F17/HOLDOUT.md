# F17 holdout freeze

Written 2026-12-03T23:44Z, before any holdout input was fetched or opened, and before any F17 result existed.

## Selection (code/fetch_f17.py, split `holdout`)
No package below was fetched by F15 or F16 (checked against their fetch scripts).
- **H17-npm** (collection, one object per file): lit 3.2.1, preact 10.25.4, chart.js 4.4.7, d3 7.9.0, graphql 16.10.0,
  ajv 8.17.1, pino 9.6.0, fastify 5.2.0, mongoose 8.9.3, svelte 5.16.0.
- **H17-json** (collection): cldr-dates-full 45.0.0, every .json member.
- **H17-bin** (collection): the .so members of the cp312 manylinux x86_64 wheels of psutil 6.1.1, bcrypt 4.2.1,
  lz4 4.3.3, xxhash 3.5.0, mmh3 5.0.1, ruamel.yaml.clib 0.2.12, kiwisolver 1.4.8, brotli 1.1.0.
- **H17-mix**: the union of H17-npm, H17-json and H17-bin in one store (keys keep their family prefix).
- **H17-ver** (one key, 6 versions, lifetime track): lodash 4.17.10, 4.17.11, 4.17.15, 4.17.19, 4.17.20, 4.17.21,
  member package/lodash.js.

Wire files are checked against the registry digests; every object's SHA-256 is written to manifest-holdout.tsv at
fetch time and copied into raw/ with the confirmation receipts.

## Acceptance
Rules for each track are appended below, with a timestamp, before the holdout fetch. Results are reported
whatever they are; a deviation (missing package, fetch failure, rule change) is recorded here before measurement.

### Acceptance rules, appended 2026-12-04T00:22Z (before the holdout fetch; dev results so far in STATE.md)

Track A, dictionary assignment for a cold pack (family = one pack stand-in, records = distinct CDC chunks in SHA
order, 32 KiB dictionaries; totals are the independent Go evaluator's decode-verified bytes: records + dictionary
streams + per-record framing, every record decoded and compared).
- **A-H1 (multi-dictionary packs pay):** the cheap rule `km16` (codec-space k-means, 16 clusters, each record to its
  cheapest last-round dictionary or none) total <= 0.97 x the single COVER dictionary total, on H17-npm AND H17-mix.
  H17-json and H17-bin are reported, not ruled (dev binA gained 1.4%, jsonA mostly from choosing one dictionary).
- **A-H2 (the cheap rule is near the exact optimum over the same candidates):** `km16` <= 1.015 x the MILP optimum
  (model totals) on every holdout family.
- **A-H3 (model = realized):** decode-verified totals within 0.5% of the model totals for none, engine, cover, km16,
  milp; every record decodes to its bytes.

Track B, dependency lifetime (real engine 89cf2f4 + research hooks; CLI default optimize policy, plan cache off).
- **B-H1 (defect reproduces):** H17-ver as six separate objects, delete the oldest three, prune, reclaim, optimize:
  the base engine's store after that pass is >= 1.05 x the survivors optimized fresh. Reported either way.
- **B-H2 (research start):** on the same run with the pin-free start, the post-deletion pass's planned objective and
  realized allocation are both <= the base engine's.
- **B-H3 (no regression without pins):** H17-npm, delete every other package: with the research start every step's
  allocation and planned objective are within 0.5% of the base engine's.
- **B-H4 (rolling):** H17-ver rolling window 3, eager: the research start's sum of planned objectives over epochs
  <= the base engine's. Sum of allocation is reported, not ruled (dev vue-roll rose 1.5%).

Size guard: if a collection exceeds 64 MiB of distinct CDC chunks, the Track A matrix uses every k-th file in name
order (k the smallest that fits) and the deviation is recorded here before its matrix runs.

### Deviation, 2026-12-04T00:23Z (fetch only, nothing measured)
The first holdout fetch stopped at H17-bin: at least one pinned package publishes no cp312 wheel (abi3 only). For such
packages the fetch takes the abi3 manylinux x86_64 wheel (same .so selection); the manifest records which file each
object came from. No rule changes.

### Size guard applied, 2026-12-04T00:25Z (counted before any holdout matrix ran; code/zeros3_f17_ctx_test.go mode count)
Distinct CDC chunk bytes: H17-npm 17,932,640; H17-json 69,005,213 (> 64 MiB); H17-bin 22,043,654; H17-mix
108,981,507 (> 64 MiB). H17-json and H17-mix use every 2nd file in (family, name) order (`F17_EVERY_K=2`), the smallest
k that fits. H17-npm and H17-bin are used whole. Track B is unaffected.

### Timestamp correction, 2026-12-04T00:29Z (nothing measured is affected)
The three section headings above first carried mistyped times (00:31Z, 00:33Z, 00:37Z, later than the clock). The session
log gives the real order, now in the headings: rules appended 00:22:28Z; first fetch (stopped at H17-bin) and the abi3
deviation 00:23:31Z; refetch complete 00:24:27Z; size count 00:24:46Z; size guard 00:25:32Z; first holdout measurement
launched 00:25:55Z. The rules text is unchanged.

## Results (frozen rules, evaluated 2026-12-04T01:15Z)
Track A (raw/holdout/ctx-matrix.jsonl, ctx-solve.jsonl, ctx-eval.jsonl; totals in bytes, decode-verified):

| family | none | engine | COVER | km16 | exact (MILP) | km16/COVER | km16/exact | exact vs COVER |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| H17-npm | 5,204,486 | 4,728,914 | 4,567,822 | 4,458,468 | 4,395,018 (11 dicts) | 0.9761 | 1.0144 | -3.8% |
| H17-json (every 2nd file) | 4,542,917 | 4,006,723 | 3,213,135 | 2,553,928 | 2,414,990 (12) | 0.7948 | 1.0575 | -24.8% |
| H17-bin | 5,595,531 | 5,556,840 | 5,507,743 | 5,363,805 | 5,278,678 (7) | 0.9739 | 1.0161 | -4.2% |
| H17-mix (every 2nd file) | 7,181,584 | 6,737,763 | 6,039,612 | 5,852,888 | 5,732,558 (12) | 0.9691 | 1.0210 | -5.1% |

- **A-H1 FAIL**: km16 <= 0.97 x COVER holds on H17-mix (0.969) but not on H17-npm (0.976).
- **A-H2 FAIL**: km16 <= 1.015 x exact holds on H17-npm (1.014) only; H17-json 1.058, H17-bin 1.016, H17-mix 1.021.
- **A-H3 PASS**: all 20 decode-verified totals equal the model totals to the byte; every record decoded to its bytes.
- Not ruled: the exact assignment beats COVER by 3.8-24.8% on every holdout family; H17-npm real cold packs in the
  engine (raw/cold-md.jsonl) 4,393,959 B exact plan vs 4,740,100 B for unmodified 89cf2f4 (-7.3%).

Track B (raw/holdout/life.jsonl, roll.jsonl):
- **B-H1 FAIL**: H17-ver, oldest three deleted: 151,552 B = the survivors optimized fresh (1.00x); the defect did not
  occur on this deletion (the same run in the later screen agrees: raw/strand-screen.tsv mask 111000).
- **B-H2 PASS** (equality): the research start produced the same plan and allocation.
- **B-H3 PASS** (equality): H17-npm, every step identical with the research start.
- **B-H4 PASS** (equality): H17-ver rolling window 3, sum of planned objectives identical; sum allocation 909,312 vs
  clairvoyant 888,832 (1.023x) in both lanes.

Everything measured on holdout data after this point (sampled opening, sample-trained candidates, the stranding
screen of H17-ver) is post-holdout exploratory and labeled so where reported.
