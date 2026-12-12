# DF81 frame and dictionary encoder handoff

Base is `4074ce8cc838b1dfee37962979978d1adcefa1ea`, engine blob
`35aa81b3156f777d4d929b35fd3ea93998caff60`. These are audit artifacts;
they do not change another branch or a product default.

- [MA2053](MA2053): exact frame bookkeeping (layout only when consumed,
  sized copy collection and final envelope, skip disabled demotion).
  144 release comparisons, eight focused and seven individually passing race
  cases, canonical amd64/arm64 builds. Optional planner timing separate.
- [MA2056](MA2056) and [MA2057](MA2057): isolated exact dictionary writer
  reuse and rolling window scorer. Writer alone cut allocated bytes 36–42%
  and median encode wall 7–11%; rolling scoring reduced median encode wall
  5–13%, with ties, output and layout unchanged.
- [MA2059](MA2059): adaptive negative filter achieved exact position lists and
  3.5–11.6% less encoder allocation. Keep separate until mixed qualification.
- [MA2052](MA2052), [MA2054](MA2054), [MA2055](MA2055): bounded losing
  output, fused coding, and residual assembly are reproducible experiments,
  not product selections.
- [LR665](LR665): copy-local dictionaries traded 0.5–1.3% pooled extra
  envelope bytes for materially less encode time, with a 6.4% member penalty.
  [LR666](LR666): age-first selection changed no ordinary member out of 60.
  [LR667](LR667): grouped payloads shrank 9–12% but multiplied modeled
  sparse reads 6.6–7.9×. No policy or format recommendation.

Encoder edits re-key the O/P plan-cache namespaces. Assemble multiple edits
using their generators on a pristine checkout, format once and regenerate
producer identity once, rather than overlay individual stamped patches.
Check exact packed bytes and decode before comparing optimizer time.

## Exact patch selection

- [MA2060](MA2060) writer reuse and [MA2061](MA2061) rolling scorer are
  independently qualified; [MA2062](MA2062) confirmed writer-only CPU cuts
  17–19% in the encoder holdout. The practical first pair to try when optional
  dictionary modes matter, not a blanket claim about default workloads.
- [MA2063](MA2063) is the exact full bundle, proven with 54 signed responses
  through reclaim/reopen as well as race and both Linux builds.
- [MA2058](MA2058) found mixed whole-planner results for MA2053 and a recurring
  nginx incumbent timing regression. Don't infer a whole-planner speedup or
  promote all bookkeeping changes solely because encoder allocations fell.
- [LR668](LR668) literal-adjacent dictionaries nearly matched the single-window
  byte size on disjoint files, but policy is experimental. [LR670](LR670)
  ruled out the tested group-format frontier for ordinary sparse readers.

## Later planner and expiry controls

- [MA2066](MA2066): the previous nginx timing regression didn't repeat
  consistently in the same binary. Small allocator improvements repeated;
  don't attribute the result to the copy loop or claim a planner win.
- [LR672](LR672): local dictionaries left the physical live footprint
  unchanged, but retained curl files occupied 8,192 more bytes after expiry.
  No dictionary chooser policy change.
- [MA2067](MA2067): read-side preallocation is independent of the encoder
  bundle and leaves reviewed producer digests unchanged. Targeted to
  multi-segment dictionaries. Single-window allocation is unchanged.

## Reader costs and local budgets

- [MA2070](MA2070) is a verified read-only one-span view; [MA2072](MA2072)
  found 4–5% less allocation on actual curl/zstd signed cold reads, no
  portable latency guarantee. The view includes MA2067's copy fallback.
- [MA2068](MA2068) found no repeat-descriptor memo worth shipping.
- [MA2076](MA2076) and [MA2077](MA2077) identify a separate local frame
  backing-capacity undercount. Keep capacity and actual process RSS distinct;
  the default budget includes a minimum of sixteen frames.
- [LR674](LR674) and [MA2075](MA2075) leave journal layout and key memos
  unchanged: guard-preserving savings are limited and pool-state noise
  explained the apparent larger replay allocator result.
- [MA2078](MA2078) is the standalone accounting candidate: measured
  backing stays close to the soft budget under the constructed
  pressure case, exact signed and evicted-frame replay pass. Use for
  memory accounting, not as a blanket latency optimization.
- [MA2084](MA2084) contains the tested read-side portfolio with one source
  stamp. Under the constructed pressure test, [MA2082](MA2082) measured
  26.1→8.9 MiB additional live Go heap. [MA2081](MA2081) measured extra
  reverse-sweep CPU from re-decodes; ordinary signed [MA2080](MA2080)
  showed unchanged admission counts and noisy timing.

## Authority and compiled-program additions

- [MA2089](MA2089) narrows compiled program offsets and preserves the
  wide fallback. [MA2093](MA2093) found approximately 9% less held
  native program heap; [MA2097](ma2097) rejected the fixed admission
  guard as a general default. [LR676](lr676) found batch compaction
  added 15–19% temporary allocation for at most two extra hits.
- [MA2094](ma2094) is the combined read/authority portfolio, qualified
  as one patch with both architectures and six race groups. It uses
  the original four-piece parser gate.
- [MA2095](ma2095) is a separately qualified conservative parser patch
  with the 64-piece lower cutoff and unchanged 256-piece digest gate.
  [MA2096](ma2096) confirms allocation reductions in a separate signed
  zstd holdout, not a blanket CPU gain. Do not stack MA2095 onto MA2094.
- [MA2098](ma2098) found variable piece geometry in every full archive.
  [MA2099](ma2099) improves isolated cut bookkeeping without changing
  any boundary; that is not an ingest performance result.

## Qualified reader-only bundle

- [MA2108](ma2108/) is the newest combined patch. It takes MA2095's
  stricter cutoff, [MA2105](ma2105/) lazy pin prefetch work, and
  [MA2106](ma2106/) segmented compiled-cache histories. 54 exact signed
  responses, 11 focused and nine race checks, both Linux builds.
  Choose one combined patch from pristine DF81; do not stack MA2094.
- [MA2103–04](ma2103/) measured 192 KiB less idle Go heap per real
  opened store and tested cold/partial cache growth separately.
  [MA2109](ma2109/) tests independent journal scratch and is not included.

## Qualified reader, journal and source bundle

[MA2118](ma2118/) combines MA2108's reader portfolio with the
[verified journal binding](ma2113/) and [one-copy producer identity](ma2117/)
patches. Apply to pristine DF81 instead of stacking stamped artifacts.
Exact sealed replay, 54 signed responses, 14 focus groups, 12 race
groups, both Linux builds, and clean portable application passed.
Per-scenario allocations are in the component reports, not a single
end-to-end performance claim.

## Integrated DF81 choice

[MA2129](ma2129/) combines the exact MA2118 and MA2128 portfolios
from pristine DF81. It is a single stamped patch, not another layer
to apply on either smaller option. It passed 54 exact signed responses,
17 focus and 15 race groups, clean application and both Linux builds.
No prototype sealed-segment consolidation is included.

## Grouped-authority refresh

[MA2137](ma2137/) supersedes MA2129 when the grouped reader is in
scope. The combined patch includes [MA2135](ma2135/) under a single
producer stamp and passes 21 focus and 19 race groups. Do not stack
these patches. [MA2136](ma2136/) reports exact intermittent-append
replay: 8,400 signed responses; 27% fewer allocated bytes at 1% dirty
reads, with the no-append control flat.

## Integrated authority I/O choice

[MA2160](ma2160/) is the current single patch from pristine DF81. It
includes MA2145 plus qualified seal-open, seal-write, density-aware
compaction, deciding-tomb and typed closure changes. Apply instead of
stacking. [MA2162](ma2162/) is a separate wide-publish allocation patch.
No idle-group policy, checksum algebra, or index-format experiments are
part of either artifact.

[MA2181](ma2181/) supersedes MA2160 for this full pinned portfolio.
It adds the qualified wide publication/decoder and exact warm/cold
planner patches. One patch from pristine DF81, not a stack. All 36
focused and 33 race groups passed. Experimental idle reclaim, duplicate
price memo and CRC arithmetic are excluded.
