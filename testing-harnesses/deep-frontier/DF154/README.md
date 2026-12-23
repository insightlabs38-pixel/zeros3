# DF154: edit stacks, long histories of large contents
Baseline research/next 3286e72a (DF148-DF151, engine 41fabe8c). Contributor slot 3; DF155 integrates and qualifies. Candidate engine blob 60888df7.
New delta envelope `ZH2`, store feature `hstack1`. Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. KB = 1000 bytes.
**Outcome: a history of contents of 8 MiB and more is kept as one whole version and a segment of edits per version, on by default where the planner's prices choose it. Held-out
large text and source histories end 42-64% smaller with 27-32% less maintenance CPU; binaries and dense edits are left as they were.**

## What was missing (raw/screens.txt)
- Joint blocks (DF138) are written and decoded whole and every member that moves is proved, so they stop at 32 MiB and at edits of 32 KB. Larger contents had single deltas
  at most two deep: a history grows as a star, and the planner opens a new whole version after every four releases of Debian's index (14, 25, 36, 47 MB).
- The windowed delta itself takes 1.5 (Debian) to 2.4 times (npm names) what its own matches take as three columns: 1 MiB frames, each with a digest, a directory and streams of its own.
- Versions of large contents share little *beyond* their parent: coding all edits of a window together saves nothing over each alone. So there is nothing to rewrite jointly.

## What was built (zeros3.go, section 16e1c)
- **Segment**: one version's edits over the one before, cut into windows of 8 KiB of edits however much content that spans. **Envelope**: the segments from an outside base
  to the version. Records share segments as ordinary pieces. An arrival writes one segment and one record; nothing published moves.
- **Read**: edits are composed per 32 KiB of output as for a joint block (depth one, same executor and caches); each segment decodes only the windows the range meets.
- **Planning**: the matches of the pairs discovery tries anyway, stated as segments. Offers: on the parent's stack, over a base alone, and, where segments are tiny or the
  path is at its limit, composed over an earlier version. An import is offered as a tree; where discovery left a family in parts, neighbours in time are matched, at most 8 a pass.
- **Anchors** are placed by price: once a path's edits outweigh a whole version, the next arrival becomes a base (after some 50 segments in the scale run). No fixed interval.
- **Locality**: a copy under 128 bytes from over 64 KiB off the diagonal becomes literals. It costs 0-15% of a segment (mdn 38%) and takes the 64 KiB blocks a composed MiB
  touches from 18-128 to 17-32; before that rule deep versions read 1 MiB three times slower than the baseline.
- **Bounds**: 64 segments and 16 MiB of decoded edits a path as planned (255 and 64 MiB in the format), segments of at most 1/64 of the content and 1 MiB.

## Results: real scheduler, every version read back and compared, `verify -deep` clean (code/life.sh; new/base)
**Held-out set** (8 families, listed before the fetch; engine frozen before it). Releases arrive one by one. The candidate has later repairs (below), so it ran again: sizes are
equal but for material-symbols (0.99 to 0.94) and typescript after quiet days (0.93 to 0.95). Both runs are in raw/heldout.txt; candidate:

| | versions, MB each | end KB | | mean | CPU | written | peak RSS |
|---|---|---|---|---|---|---|---|
| Debian source index | 14, 70 | 46174 to 16544 | **0.36** | 0.55 | 0.73 | 0.44 | 0.78 |
| Go 1.25 source tar | 9, 146 | 54002 to 31396 | **0.58** | 0.76 | 0.68 | 0.67 | 1.00 |
| typescript.js | 24, 9 | 5284 to 4768 | 0.90 | 0.96 | 0.93 | 0.95 | 1.01 |
| cities.json (reordered now and then) | 24, 21 | 7414 to 6947 | 0.94 | 0.97 | 0.84 | 0.91 | 0.95 |
| material-symbols, 18 versions over 8 MiB | 110, 8 | 3568 to 3371 | 0.94 | 0.99 | 1.07 | 1.10 | 1.14 |
| controls, frozen engine only: mapbox (dense edits), esbuild (ELF), lxml wheels | | | 1.00 | 1.00 | 1.02-1.04 | 0.98-1.01 | 0.93-1.07 |

- **Imported at once** (frozen engine, 4 families): Debian 0.46, Go 0.62, cities 1.00, typescript 1.05. CPU 0.69-1.11; peak RSS up to 1.22.
- **Sliding window** (frozen engine, 4 families, 4-6 kept): mean 0.96, end 1.00, after quiet days 1.03 (typescript 1.08: a dead base is held for longer); CPU 0.80, written 0.79.
- **Scale** (raw/scale.txt; mdn data, 90 versions of 14-21 MB, post hoc): end 10387 to 6140 KB (0.59), mean 0.57, CPU 1241 to 664 s, written 1.11. The baseline keeps 7 whole versions, the candidate 2.
- **git** (`repack -adf`, window 10, depth 50, same versions) packs Debian in 16.5 MB, as here, typescript in 3.5 (here 4.8) and mdn in 2.5 (here 6.1, 5.1 after quiet days). It repacks the
  whole history for that and reads whole blobs only; on such 9-20 MB texts a quarter to a half of the bytes is still there to be had.
- Development: Debian amd64 index, 16 days: 47.4 to 16.5 MB, CPU 129 to 84-100 s. npm names, 10 days of 125 MB: 53.3 to 29.5 MB.

**Reads** (raw/reads.txt; one core, held-out stores; mean us, base / new)

| | first 4 KiB | again 4 KiB | first 64 KiB | first 1 MiB | whole, ms |
|---|---|---|---|---|---|
| Debian sources | 742 / 1054 | 94 / 89 | 998 / 1235 | 6381 / 4704 | 338 / 254 |
| Go source | 1293 / 1171 | 167 / 175 | 1670 / 1711 | 7710 / 8543 | 696 / 706 |
| typescript | 1198 / 725 | 41 / 32 | 3160 / 1683 | 16619 / 8457 | 61 / 45 |
| cities | 645 / 585 | 47 / 40 | 874 / 802 | 3837 / 3708 | 73 / 71 |
| mdn, 90 versions | 2878 / 2174 | 37 / 33 | 5084 / 3825 | 19788 / 14372 | 89 / 88 |

Means hide depth: at 40 segments and more a first 4 KiB of mdn takes 4-5 ms and a whole read 140-160 ms, about 2 and 1.4 times what the same version takes in the baseline.
A first small read costs about 0.1 ms per segment of the path. The planner prices it at about three times that, so its paths are cautious.

## Failed first, and what changed
- Segments for every pair: esbuild's plan cache grew from 8 to 53 MB and its CPU doubled. Only sparse edits are stated now.
- Segments dropped when larger than the pair's own delta: mdn's chain broke and the store ended 29% *above* the baseline. Up to twice is accepted.
- Stacks from 1 MiB: angular (1.2 MB) +7%. Joint blocks keep contents under 8 MiB; angular is then level with the baseline (0.996).
- Segments cached under the joint blocks' kind `J` moved that kind's producer identity (TestDF45ProducerMutations): they are now results of the pair's trial, kind `P`.
- Composing long paths anew in every pass took more than half of a plan; keeping the results on disk wrote 9 MB an arrival instead. They are now made only where they can pay.
- The frame list of a 146 MB content was built for every read (warm 4 KiB 317 us); the last few lists are shared (174 us).

## Tried and not kept (raw/screens.txt)
A dictionary of what recurs between windows (0 to -5% at 8 KiB windows, a loss at 64); joint windows over versions (4-34% larger than each version alone); 32 KiB windows (5-13% smaller, a deep 4 KiB read decodes four times as much).

## Limits
- One host, one run per cell, two runs side by side, no A/A: the same plans differed by up to 8% in CPU between two runs. Contents under 8 MiB, binaries and dense edits gain nothing.
- Edits of deleted versions stay while later versions are stated over them. Records name every segment: 34 bytes each, about 5 KB at 50 segments.
- Large imports hold more edits while planning (RSS +16-22%). The plan cache (disposable) holds a segment per tried
  pair: 5.2 against 2.9 MB on the Debian index. DF152 and DF153 were not combined with this.

## Tests (raw/tests.txt). No fast, authority or other blanket gate was run
zeros3_df154_test.go: round trip and composition; life cycle (arrive and import, both encoders: ranges, reopen, reclaim, refusal by a peer without the feature, transfer, repair, half the
versions and then the base retired, replanning); an arrival moves no published record; damage; bounds; a fuzz target. Focused neighbours in both storage modes.

## For DF155
- **Taken:** envelope magic `ZH2`, feature `hstack1`, store files unchanged. Segments and folds live in the plan cache under kind `P`.
- `authDeltaBody.joint` is now an interface (`deltaFrames`); `composedBody` opens any record whose frames are composed. `rgOpt.stack`, `rgOpt.layers` (pieces met by segment), `touchUnits` takes the unit list.
  `dwDcoreWParams.Ops` hands out the windowed matcher's operations.
- Independent of DF152 and DF153. A cheaper proof (DF153) would lower `jhPlanProof` for moves here as well (`stackOpt`, `stackOpts`).
- Expected conflicts: feature lists (`unknownFeature`, caps, `authRecordFeatures`, export), `rgOpt`, `encodeFor`, the end of `generate`. Regenerate the source map (one new row) and producer sums.
- A build without `hstack1` refuses the store by name; `authority revert -all -apply` removes the feature and the baseline opens the result (code/compat.sh, both checked).

Read: DF138, DF136, DF137, DF139 reports and DF138's code; Bhattacherjee et al. (PVLDB 2015), whose recreation cost is a sum over the path, which composition reduces to the base plus the windows a
range meets; Mercurial's revlogutils/deltas.py, which bounds a chain by fixed multiples of the text's size where anchors here are priced. perf-book was not consulted again.
Commands: headers of code/*.sh and *.py; corpora by code/fetch154.py.
