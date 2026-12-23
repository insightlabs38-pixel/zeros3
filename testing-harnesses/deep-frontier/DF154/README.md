# DF154: edit stacks, long histories of large contents
Baseline research/next 3286e72a (DF148-DF151, engine 41fabe8c). Contributor slot 3; DF155 integrates and qualifies. Candidate engine blob @BLOB@.
New delta envelope `ZH2`, store feature `hstack1`. Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. KB = 1000 bytes.
**Outcome: a history of contents of 8 MiB and more is kept as one whole version and a segment of edits per version, on by default where the planner's prices choose it. Held-out
large text and source histories end 42-64% smaller with 31-33% less maintenance CPU; binaries and dense edits are left as they were.**

## What was missing (raw/screens.txt)
- Joint blocks (DF138) are written and decoded whole and every member that moves is proved, so they stop at 32 MiB and at edits of 32 KB. Larger contents had single deltas
  at most two deep: a history grows as a star, and the planner opens a new whole version every 4 to 6 releases (Debian's index: 14, 25, 36, 47 MB).
- The windowed delta itself takes 1.7 (Debian) to 2.4 times (npm names, botocore) what its own matches take as three columns: 1 MiB frames, each with a digest, a directory and streams of its own.
- Versions of large contents share little *beyond* their parent: coding all edits of a window together saves nothing over each alone. So there is nothing to rewrite jointly.

## What was built (zeros3.go, section 16e1c)
- **Segment**: one version's edits over the one before, cut into windows of 8 KiB of edits however much content that spans. **Envelope**: the segments from an outside base
  to the version. Records share segments as ordinary pieces. An arrival writes one segment and one record; nothing published moves.
- **Read**: edits are composed per 32 KiB of output as for a joint block (depth one, same executor and caches); each segment decodes only the windows the range meets.
- **Planning**: the matches of the pairs discovery tries anyway, stated as segments. Offers: on the parent's stack, over a base alone, and composed over the middle or the bottom of
  a long path. An import is offered as a tree; where discovery left a family in parts, neighbours in time are matched, at most 8 a pass.
- **Anchors** are placed by price: once a path's edits outweigh a whole version, the next arrival becomes a base (after 52 segments in the scale run). No fixed interval.
- **Locality**: a copy under 128 bytes from over 64 KiB off the diagonal becomes literals. It costs 0-15% of a segment (mdn 38%) and takes the 64 KiB blocks a composed MiB
  touches from 26-128 to 17-32; before that rule deep versions read 1 MiB three times slower than the baseline.
- **Bounds**: 64 segments and 16 MiB of decoded edits a path as planned (255 and 64 MiB in the format), segments of at most 1/64 of the content and 1 MiB.

## Results: real scheduler, every version read back and compared, `verify -deep` clean (code/life.sh; new/base)
**Held-out set** (8 families, listed before the fetch; engine frozen before it; raw/heldout.txt). Releases arrive one by one:

| | versions, MB each | end KB | | mean | CPU | written | peak RSS |
|---|---|---|---|---|---|---|---|
| Debian source index | 14, 70 | 46174 to 16544 | **0.36** | 0.55 | 0.67 | 0.47 | 0.84 |
| Go 1.25 source tar | 9, 146 | 54002 to 31400 | **0.58** | 0.76 | 0.69 | 0.68 | 0.99 |
| typescript.js | 24, 9 | 5284 to 4768 | 0.90 | 0.96 | 0.93 | 1.03 | 0.99 |
| cities.json (reordered now and then) | 24, 21 | 7414 to 6947 | 0.94 | 0.97 | 0.83 | 0.86 | 1.00 |
| material-symbols, 110 versions, 18 of them over 8 MiB | 110, 8 | 3568 to 3523 | 0.99 | 1.00 | 1.03 | 1.02 | 1.17 |
| controls: mapbox (dense edits), esbuild (ELF), lxml wheels | | | 1.00 | 1.00 | 1.02-1.04 | 0.98-1.01 | 0.93-1.07 |

- **Imported at once** (4 families): 0.46, 0.62, cities @CITIMP@, typescript 1.05. CPU 0.69-1.06; peak RSS up to 1.22.
- **Sliding window** (4 families, 4-6 kept): mean 0.96, end 1.00, after quiet days 1.03 (typescript 1.08: a dead base is held for longer); CPU 0.80, written 0.79.
- **Scale** (mdn data, 90 versions of 14-21 MB, post hoc): @SCALE@
- Development: Debian amd64 index, 16 days: 47.4 to 16.5 MB, CPU 129 to 100 s. npm names, 10 days of 125 MB: 53.3 to 29.5 MB.

**Reads** (raw/reads.txt; one core, held-out stores; mean us, base / new)

| | first 4 KiB | again 4 KiB | first 64 KiB | first 1 MiB | whole, ms |
|---|---|---|---|---|---|
| Debian sources | 612 / 1012 | 86 / 136 | 852 / 1182 | 5540 / 4403 | 307 / 236 |
| Go source | 1160 / 1248 | 157 / 285* | 1603 / 1799 | 7146 / 8235 | 652 / 680 |
| typescript | 983 / 647 | 38 / 34 | 2643 / 1404 | 13728 / 7050 | 51 / 39 |
| cities | 586 / 597 | 44 / 57 | 771 / 791 | 3649 / 3548 | 69 / 67 |

*Before the frame lists of large contents were shared; with them the deepest version went from 317 to 174 us (one version, code/prof.sh).
A first small read costs about 0.1 ms per segment of the path. The planner prices it at about three times that, so its paths are cautious.

## Failed first, and what changed
- Segments for every pair: esbuild's plan cache grew from 8 to 53 MB and its CPU doubled. Only sparse edits are stated now.
- Segments dropped when larger than the pair's own delta: mdn's chain broke and the store ended 29% *above* the baseline. Up to twice is accepted.
- Stacks from 1 MiB: angular (1.2 MB) +7%. Joint blocks keep contents under 8 MiB; angular is then level with the baseline (0.996).

## Tried and not kept (raw/screens.txt)
A dictionary of what recurs between windows (0 to -5% at 8 KiB windows, a loss at 64); joint windows over versions (0-34% larger than each version alone); 32 KiB windows (1-13% smaller, a deep 4 KiB read decodes four times as much).

## Limits
- One host, one run per cell. CPU was taken with two runs side by side; no A/A. Contents under 8 MiB, binaries and dense edits gain nothing.
- Edits of deleted versions stay while later versions are stated over them. Records name every segment: 34 bytes each, about 5 KB at 50 segments.
- Large imports hold more edits while planning (RSS +16-22%). The plan cache (disposable) is 1-2 times the baseline's on these families. `DF152`-`DF155` interplay was not run.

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
