# DF138: joint edit histories
Baseline research/next 6a8f1808 (DF132-DF135, engine 09f279f0). Contributor slot 3; DF139 integrates and qualifies. Candidate engine blob 1ff1fcdd
(measured and tested as 310d618f; one comment changed since).
New delta envelope `ZH1`, store feature `jhist1`. Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. KB = 1000 bytes. "base" is the baseline engine.
**Outcome: a block of edits shared by the versions of a history is adopted, on by default where the planner's prices choose it. It pays on
histories of about 20 versions and more with small edits: disk -19% at the end, for slower first reads. Short histories are level.**

## What was missing (raw/screens.txt)
- A pairwise plan bounds depth at 2, so a long history is a star or a shallow tree. Published programs of 48 vue releases: star 288-362 KB, best two-level tree
  83, chain 36; 40 daily OUI catalogues: star 151, chain 15. Only a chain is small, and a read cannot walk 47 links.
- The planner then opens a new full root every ten releases or so. The old ones stay, because nothing moves a root's dependents with it.
- ELF files have nothing to share: jointly coded literals of esbuild deltas are 99% of the separate ones (rollup 92%, JS and JSON 37-61%).

## What was built (zeros3.go, section 16e1b)
- **Block.** A tree of edits over at most four outside bodies; literals, lengths and distances of all members are three columns, coded together
  (raw, DEFLATE or DF135's static coder). 47 vue releases take 21 KB, 39 OUI catalogues 7 KB.
- **Record.** Each member keeps its own ordinary delta record: the block as envelope, one outside base as dependency, found in the block by its digest.
- **Read.** The edits on a member's path are composed into one program per 32 KiB, so it runs as a delta of depth one, through the same executors, caches and
  checks. The deepest of 47 members costs about 0.2 ms more than a plain delta on its first read, nothing measurable once its program is cached.
- **Retention.** A member needs no other member's record or body. Edits of deleted versions stay in the block, paid for, until it is written again.
- **Planning.** Cheap deltas found by discovery span a family; parts of one directory's history are linked by at most 8 cached trials. Offers: what is in no block yet,
  or everything; over the most used base or over all present ones; blocks of 64 or 16. The search takes an offer whole (single moves cannot reach it). Moving a member is charged
  its proof (it is read whole), so a new release starts as a plain delta and joins later. Offers are priced in DEFLATE; only published blocks are coded statically.

## Results: real scheduler, every version read back, `verify -deep` clean (code/life.sh; new/base)
**Confirmation set** (8 families, 6 of them 20-30 releases long; fixed before its fetch, nothing changed after it; raw/confirm.txt):

| geometric mean | disk, mean | disk, end | after 3 quiet days | maintenance CPU | writes | modeled whole reads |
|---|---|---|---|---|---|---|
| releases arrive one by one (two runs) | **0.88** | **0.81** | 0.90 | 1.05, 1.06 | 1.06, 1.08 | 1.03 |
| the newest 6 are kept | 0.98 | 0.99 | 1.00 | 1.03 | 1.06 | 1.01 |
| the history is imported at once | **0.89** | **0.89** | 0.91 | 1.00 | 0.98 | 1.01 |

- video.js 1663 to 1098 KB, simple-icons 3519 to 2482, ace 758 to 549. The Go/Rust addon, ol and the small JSON file are byte-identical. Worst cells: axios CPU 1.5x
  and quiet size 1.22x; simple-icons with 6 kept 1.41x at the end (a dead root not collected yet: its live content is level).
- **Held-out sets 1 and 2** (freeze 1; histories of 6-12; raw/hold*.txt): 0.95-1.00 at the end by lifecycle, CPU 0.99-1.10, most families unchanged. Highcharts 1356 to 1126 KB; no family grew by more than 1%.
- Development, OUI catalogue, 40 releases of 5.7 MB: 5255 to 2347 KB after quiet days.

**Where the bytes come from** (raw/canonical.txt: everything a store keeps, written into one fresh pack). By this measure the confirmation set is **level** (-14.9 to +11.6%), OUI -8%,
aws-sdk -30%, svelte -32%, reactdom imported +26%. DF132's reference already makes similar roots cheap *when they share a pack*; on disk they mostly do not, because full packs are not rewritten.
Most of the saving is that fewer full roots exist. Nominating the root to the pairwise planner alone (code/hub.patch) takes OUI to 2363 KB and does nothing for vue
(602 KB, base 537); against it blocks take 3% (OUI) and 27% (vue) off mean disk.

**Archive profile** (development, one import): canonical vue 304 to 172 KB, next.js 834 to 596, OUI 2234 to 1924, angular 652 to 743.

**Reads get slower** (raw/confirm-reads.txt; in process, five confirmation stores, mean first read; DF132 reference pages kept / cold):

| new/base | video.js | simple-icons | ace | plotly | axios |
|---|---|---|---|---|---|
| first 4 KiB | 1.47 / 1.43 | 1.43 / 1.39 | 1.03 / 1.34 | 1.50 / **0.22** | 1.64 / **0.63** |
| whole | 1.17 / 1.21 | 1.06 / 1.04 | 0.87 / 1.01 | 1.32 / 0.97 | 1.44 / 0.76 |

With pages kept that is 0.01-0.28 ms per first 4 KiB, 0.02-1.0 ms per 64 KiB and at most 4.3 ms per whole object; warm 4 KiB ranges take 2-9 us more. Part is the block, part a base further
away: on development stores plain deltas of the new plans slowed down too.
The model foresaw 1-2% on whole reads (21% on axios). At the planner's rates (4 KB per ms whole, 20 B per us sparse) video.js and simple-icons pay clearly, plotly breaks even.

## Failed first, and what changed
- One regroup per arrival proved every member again (OUI CPU +43%): moves are now charged their proof. Offering the latest release as base moved roots for ever: dropped.
- The deep held-out set (raw/deep-freeze1.txt: disk 0.82, **CPU 1.21**) showed static encoding of every offer. Freeze 2 prices in DEFLATE; the set became development data.

## Tried and not kept
- A pool of recurring novelty as second base ("multi-version factorization"): 140 KB on vue against 83 for two-level deltas. Agrees with DF132's composite pins.
- Appendable segments, so that arrivals never rewrite a block: designed, dropped before a run. One more record per read is priced above the about 1 KB it saves.
- Blocks of two or three: they save less than their header.

## Limits
- One host; end sizes swing with the time of the last pack rewrite, in both arms (read `mean` and canonical beside them). No gain for binaries, contents above 32 MiB, or fewer than 5 related versions.
- Dead edits are collected only when a plan pays for it. Planner prices do not know pack references, which is why angular loses canonically.

## Tests (raw/suites.txt). No fast, authority or other blanket gate was run
- zeros3_df138_test.go: block round trip; life cycle (ranges, reopen, reclaim, transfer and refusal by a peer without the feature, repair, half of the members and then the base retired, replanning); a second
  pass changes nothing and an arrival moves no published member; damaged and mismatched records; a decoder fuzz target (1.2 M inputs). Race clean.
- Focused groups (code/suite.sh) on freeze 2: normal 687 pass, retire-all 679 pass, 0 fail. No fixture or assertion changed, except that TestDF45ProducerMutations lists kind `J`.

## Interfaces for DF139 (and DF136, DF137)
- **Allocated:** envelope magic `ZH1`, feature `jhist1`, plan-cache kind `J`, `rgProgJoint`; kind `L` entries now hold a program class per component.
- `jhBlock.frame` returns DF131's `xdProg`: any executor of deltas runs it. `authDeltaBody.joint` is set where a body has no coded frames of its own. A producer residual (DF136) or grammar (DF137) can be a
  block's outside base like any body. `rgGraph.joint` and `searchJoint` take any offer of options that pay only together.
- Regenerate source map (srcmap.py has a new row), producer sums. A build without `jhist1` refuses the store by name; `authority revert -all -apply` removes the feature and the baseline opens the result (both checked).
- Expected conflicts: feature lists (`unknownFeature`, caps), `rgOpt`, `searchGroups`, the end of `generate`, `keepOpt`.

Read: Bhattacherjee et al. (PVLDB 2015) and Guo et al. (2024) price recreation as a sum over the path, which composition removes for small edits; Bille et al. (hierarchical RLZ, 2022) decode the
whole tree in order; Hoobin et al. (2011). perf-book 2.4 and 8.2: fields used together lie together (columns, cursors in place of searches: 159 to 22 us per frame).
Commands: code/sync.sh, life.sh, held.sh, cmp.py, canon.sh, reads.sh (headers); corpora by DF127's fetch127.py with code/*.tsv.
