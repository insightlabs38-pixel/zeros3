# DF152: planning and packing with the pack in view
Baseline research/next 3286e72a (DF148-DF151, engine 41fabe8c). Contributor slot 1; DF155 integrates, qualifies and publishes. Final engine blob ba3c49ad.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. KB = 10^3 allocated bytes without the disposable plan cache. No new format, feature, codec, flag or option.
**Outcome: maintenance packs each family of related content by itself, on by default. The archive planner prices what a family shares once. A planner with read prices is left as
it was: the honest price of shared content was built and measured there, and gains nothing.**

## What was wrong (raw/dev.txt, readcost.txt)
- **Prices.** The planner priced a whole copy alone; packs store what a family repeats once. Whole copies of 11 collections were priced at 2-6x what a fresh pack takes, and a plan of
  deltas (130 KB) could be larger than no plan (87 KB).
- **Reads.** Nothing priced that a record coded relative to its pack costs 1.2 ms more on a cold first read: twice a delta level (0.6 ms). The two errors about cancel out in the serving profile.
- **Packing.** One pack has one reference of one scale. Three releases of 13 collections took 11.2 MB as one pack, 7.1 MB as a pack per family, whatever the plan. And of the packs that repeat one
  another, the smallest were considered first, so a large pack never met the fresh release that repeats it.

## What was built (zeros3.go)
1. **A pack per family** (`relatedRecords`, in `carryLivePacksOnce`). Records that share sampled 32-byte windows are one family; from 1 MiB it gets its own pack, the rest stays together. Names play no part.
   0.3 s for 56 MB. Twelve settings of its numbers give 7.1-7.5 MB.
2. **Choice of joint rewrites** (`repeatGroup`, `packSketch`). All candidates are compared, then the least useful leave until the pass's limits fit. Sketches sample windows, 1 in 512, and see near copies.
3. **Shared prices** (`rgShare`), only where the objective is bytes (archive). A chunk costs its own part plus phrases paid once however many kept chunks hold them, kept up to date per move (submodular
   coverage). Phrases are the fingerprints discovery already caches. Planned bytes of held-out
   bundles and locale files are 2-26% above what a fresh pack takes; YAML manifests stay 1.9 and 2.8 times too high (2.2 and 4.5 before; raw/plans.txt).

## Held-out results
Each set was listed and committed before its fetch. **Set 1 found two defects in the frozen engine, so it is development data for the serving path**; set 2 confirms the final engine.

| serving profile, all families in one store, three releases kept | mean store | end | maintenance CPU |
|---|---|---|---|
| **set 2**, server over S3, two runs per arm | 4983, 4973 to 4831, 4859 KB (**-2.7%**) | +1.7% | 99.6, 86.9 to 105.2, 91.0 s |
| set 2, in process, two runs | **-3.4%** | +0.5% | level |
| set 1 (first freeze), server, two runs | 15230, 15067 to 14408, 14419 KB (-4.9%) | -2% | -6% |
| one release kept, both sets (control) | -0.3%, +0.5% | +23%, +2% | level |

- Development set: -7% mean, -12% at the end. The gain is in the middle of a history, when old and new releases overlap (set 2: 6.6 to 5.8 MB at best); end sizes swing with the time of the last rewrite.
- **Reads, serving**: first 4 KiB 0.54 to 0.45 ms CPU, cold 0.80 to 0.65 ms, in turn level (kept stores, raw/reads.txt). Over the server warm ranges took 203, 240 to 235, 305 ms for 1834 objects: noisy, not better.
- RSS +4 to +6%. Writes +1 to +5%. Fonts, random bytes and one-release stores: level.

| archive profile, in process, two runs per arm | mean store | end | deltas | first 4 KiB, CPU | objects in turn |
|---|---|---|---|---|---|
| **set 2**, final engine | **-3.0%** | -7% | 603 to 550 | 0.16 to 0.21 ms | -24% |
| set 1, engine 72fb9632 | -0.9% | +11%; +1.3% after `repack` | 375 to 140 | 0.25 to 0.17 ms | -26% |

On whole histories packed once (set 1, 12 families) archive plans are 4% smaller in all: locale files -31%, argocd +5%, half unchanged.

## Tried and not kept (raw/dev.txt)
| | |
|---|---|
| shared prices in the serving profile, relative reads free | twelve stores of one family: -8% bytes, -12% writes, half the deltas, but cold first reads +36% |
| the same with those reads at their measured price, per holder or per reader (exact, incremental) | bytes -3 to +5%, reads +10 to +24%; on four families the old and new plans are within 4% of each other under the honest objective: a flat optimum |
| pricing bytes stranded in packs that stay over half live | +1% bytes |
| splitting without joining small families | 8.2 MB instead of 7.1 |

DF95 found that more search does not help; here better prices do not either, unless the objective is size. What pays is making the packs what the planner assumes.

## Limits
- The gain needs several families or several overlapping releases in one store. Of six families measured alone on the final rules the worst mean is +3% (chart.js); echarts alone ends 14% smaller, but its first reads take 1.5 instead of 0.6 ms.
- More, smaller packs. A family above half the pack size (32 MiB of content) is not joined; content that does not compress is neither shared nor joined. Every rewrite reads its records once more.
- Under archive on a serving store, packs can rest just above half live; `repack` settles them. One host.

## Tests (raw/tests.txt). No fast, authority or other blanket gate was run
- zeros3_df152_test.go, 6 tests: incremental bytes against a count from scratch, families at any worker count, limits, sketches, family packs through releases, restart and deletion, archive plans. Nine planted defects caught.
- 58 neighbouring tests (3 more skip) and the 53 that assert plans without read prices, both modes, 128 s in all: 0 failures. Race clean. A baseline binary reads, rewrites and verifies a new store.
- **Known flake, not fixed**: TestDF27OnlineOptimizeChurn fails under load on the baseline (1 of 54) and here (3 of 54, none with a family split; prices differ between raw and packed chunks). It passed in the final run.
- Fixtures: three B6/B7 tests whose premise is that every copy is paid in full use `noPackRefs`; `repeatGroup` has a parameter more. No assertion changed.

## For DF155 (and DF153, DF154)
- Nothing reserved. `relatedRecords(batch, enc)` is the one place that decides what shares a pack; `rgShare.own/phrases/cost` with `rgEval.hold/drop` the one that prices it. An option builder needs nothing.
- DF153: if a relative record read under a delta's 0.6 ms, shared prices would pay in serving plans too: drop the two weights from `shareLinks` and add the read price. DF154: histories above 32 MiB keep the old rules.
- Regenerate source map and producer sums on the combined tree. New tests have times in raw/tests.txt. Report field `shared_bytes` is new.

Commands: `export S=<scratch>` with bin/, c/, out/, lab/ (code/); DF132's fetch132.py with code/held*.tsv; srv.sh, held3.sh, fam.sh; labs: file headers. Read: Bhattacherjee et al. (PVLDB 2015) for versions, relative
Lempel-Ziv references as in DF132/DF137; greedy cover over sampled phrases follows the usual submodular argument. perf-book 8.2 (dense counters by index).
