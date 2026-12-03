# F15 reconciliation

## Baselines
- Primary source pin `e8e86c5` (DF27 close, newest closed development batch). `research/next` was at `8915546`
  (DF28 active, provisional) when F15 claimed; DF28's commits touch the plan cache, resemblance index and remote
  collect, not the codec, dictionary, XD or pack-format code F15 studies (checked by diff before any patch).
- Main `2ac9caba60cc050a595cefef7b791aa718803c0e` unchanged. Go 1.27.0 linux/amd64, 4 vCPU, 15 GiB, ext4.
- Audit branch tip at claim: `244ebfc` (F14 close: LIMITED). F7-F14 all closed.

## What earlier work established (classified)
| Source | Claim | F15 status |
|---|---|---|
| F9-001 | 27% of LZRC's gain over Go DEFLATE-6 is Go flate's deficit vs zlib-6 | supported; F15 reports codecs against matched references |
| F9-002/007 | LZRC within ~1.2% of LZMA-6 at equal blocks; semi-static literal model not a lever | supported; entropy-stage tuning is not the frontier |
| F9-003/009 | LZRC frame mode for XD programs; residuals stay useful | queued for DF29/30 (F14 queue); F15 does not duplicate it |
| F9-004/008 | largest family gaps: 64 KiB block restarts in pins (TypeScript 417 KB of a 577 KB gap) | unresolved; F15 re-tests context retention across blocks |
| F9-010/011 | frame-local program coding loses context; copy addressing | queued (DF30); not duplicated |
| F9-012 | base choice is not the yq gap | supported (not re-run) |
| F13-005/007 | prefix fetch; 128 KiB blocks; 256 KiB/1 MiB blocks negative for reads | queued for DF31; F15 keeps 64 KiB geometry |
| DF15/DF12 | finer reuse lost history; hierarchical catalogs lost to native controls | historical negatives; F15 tests a different mechanism (selected shared context, not finer units) |
| DF23 | cold packs: LZRC + "warm-model pack dictionary" (<= 32 KiB, 4 x 128 B from <= 64 records) | the dictionary's *selection* had never been compared with a selection algorithm: F15's first lead |

## What changed since F9
DF27 closed (scheduler). DF28 active (plan cache, resemblance index, remote collect). No codec or format change
since F9's pin; F9's codec receipts still describe the engine F15 measures.

## Rejected as redundant
XD LZRC frame mode (F9-003, DF29/30), windowed residuals (F9-005), prefix fetch and 128 KiB cold blocks (F13-005,
F9-008, DF31), canonical recipe caching (F9-006), LZRC parse tuning (F9-002): all queued; F15 does not repeat them.

## Measured bottlenecks at the start (dev panel, production cold path, e8e86c5)
- Small-object collections lose most to two things no earlier audit decomposed: the pack dictionary's sampling
  (jsonA: a COVER-selected 32 KiB dictionary codes the same records 42% smaller than the engine's sampled one,
  same budget, same codec, same decoder), and per-object metadata (manifest + journal + record framing is 39%
  of the jsonA cold store, ~1 KB per object).
- `repack -recompress -record-blocks` (DF25/F9 cold method) never recodes packs whose records are all <= 64 KiB:
  small-object stores stay DEFLATE under that method. F15 measures cold stores through `tier rebalance` (the
  production cold move, DF23), which does recode them.

## Research questions chosen
1. Q1 headroom: on a pinned heterogeneous panel, where does the engine's cold store stand against independently
   decodable stronger codecs, trained-dictionary coding, pairwise conditional coding and solid references, with
   metadata charged? Which component (payload, dictionary, framing, metadata, context loss) carries the gap?
2. Q2 same-format selection: does choosing the pack dictionary by segment coverage (COVER) instead of sampling
   shrink cold stores without any format or reader change? (candidate engine patch)
3. Q3 radical: does a collection-level phrase library well beyond 32 KiB (RLZ-style, Kuruppu et al. 2010;
   Hoobin et al. VLDB 2011; Liao et al. WWW 2016) close the gap to solid coding while keeping independent block
   access, and what do scope, incremental growth, deletion, memory and blast radius cost?
4. Q4 restart loss: can a selected shared context (family/self dictionary) recover the 64 KiB restart loss of
   large objects that F9 measured, at bounded decode work?
5. Q5 ceilings: entropy stage (PPMd as a context-model control) and executable transforms (x86 BCJ) as
   discrepancies outside LZ+range-coder tuning.

## Reversal evidence named in advance
- Q2: COVER dictionaries no smaller than sampled ones on >= 2 of the dev collections, or any decode change needed.
- Q3: a 1 MiB library recovering < 25% of the gap between the 32 KiB COVER dictionary and solid on the dev
  collections, or its gain vanishing once library bytes, retention and replication are charged.
- Q4: self/family dictionaries recovering < 20% of the 64 KiB-block vs whole-object LZRC gap on ts-js/esb-elf.
