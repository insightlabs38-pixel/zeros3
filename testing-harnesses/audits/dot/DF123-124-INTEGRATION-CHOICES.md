# DF123/124 audit carry choices

Pristine owner `f6020da0439d4ae0cfb017bd66b943afba88cefd`.
Only `audit/dot` changed. These are independent recommendations,
not permission to merge or stack producer stamps.

## Narrow, useful positive carries

1. [CLI readiness](ma4798/README.md), with [broader lifecycle
   controls](ma4804/README.md): report the actual bound endpoint
   only after bind/TLS setup. Valid signed HTTP/TLS and active
   shutdown checked; route/crypto unchanged. The broader race
   harness used the identical ordinary CLI subprocess.
2. [MA4794](ma4794/README.md): the publication unit retains
   its exact 32-byte predecessor, not a copy of the frame
   group. Independent producer stamp and recovery checks.
   This is not a journal-traffic or latency improvement.
3. [MA4800](ma4800/README.md), **or** its guarded extension
   [MA4810](ma4810/README.md): bounded restore index, and
   optionally reuse preparation records only on wrapping
   windows. Never apply both forwards. Memory gain is isolated
   from the rest of `restoreNamespace`; signed behavior checked.
4. [MA4778](ma4778/README.md): reuse body digest only across
   supported replay-safe peer attempts; sign each one freshly.
5. [MA4786](ma4786/RESULTS.md): fewer allocations for grouped
   DeleteObjects. [Live holdout](ma4788/README.md) supports the
   256-key allocation result, but not a robust elapsed gain.
6. [MA4818](ma4818/README.md): same-store restore maps only
   its current native window. Existing fork uses the common
   runner but retains its eager source map. Exact normal/race
   outcomes; the giant early-refusal reduction is geometry,
   not whole-operation wall time.
7. [MA4822](ma4822/README.md): compact wide inventory after
   the original buffered response read; small path remains
   stock. The [signed holdout](ma4816/README.md) confirms
   lower retained heap, not elapsed improvement. The clean
   512-object actual restore used native batches and unchanged
   late-error behavior.

8. [MA4828](ma4828/README.md): bounded writer for wide
   snapshot-show replies after descriptor validation. Exact signed
   bodies, real ordinary/race holding both layouts, small unchanged,
   both Linux builds. [Real allocation holdout](ma4824/README.md)
   supports the larger-response allocation difference; no race timing win.

## Keep optional or defer

- [MA4772](ma4772/README.md): firm idle FD bound, at a measured
  next-hot reopen cost; decide from descriptor pressure,
  not LIST throughput.
- [MA4774](ma4774/README.md), [MA4782](ma4782/README.md) and
  [MA4792](ma4792/README.md): scoped allocation alternatives
  without decisive live elapsed evidence.
- [MA4780](ma4780/README.md), [MA4784](ma4784/README.md) and
  [MA4802](ma4802/README.md): transport/cleanup policy changes
  need compatibility and lifecycle decisions. Keep defaults.
- [MA4812](ma4812/README.md): streaming inventory retained
  less memory but slowed decode; don't adopt it wholesale.
  [MA4814](ma4814/README.md) preserves buffering and led
  to the guarded MA4822 carry above. [MA4820](ma4820/README.md)
  reduces encoding allocation in isolation.
- [MA4834](ma4834/RESULT.md): declaring exact wide length saves another
  8.39 MB per measured reply but has no ordinary paired timing wins.
  [Mechanism model](lr1170/README.md) predicts the same allocation delta
  before allocator rounding; [MA4836](ma4836/PLAN.md) tests a prepass-free
  variant restricted to canonically regenerated paged rows, not legacy.
- [MA4830](ma4830/README.md) bounds temporary portable-frame hashing
  with no compatibility or validation change; [MA4832](ma4832/PLAN.md)
  checks that it carries to the actual descriptor-only paged read.
  These are competing ways to reduce memory, not stackable savings.

## Qualification queue

- [MA4846](ma4846/README.md): catalog-only carry is qualified on this
  owner and independent of the show writer. Take it first. The [warm
  signed evidence](ma4840/RESULT.md) is 32.6→0.6 MB on 96 paged snapshots,
  without sharing validation across separate requests.
- [MA4848](ma4848/README.md): composed writer plus verified paged-row
  replay is qualified. [Independent HTTP/2](ma4842/RESULT.md) showed
  18–31% less ordinary CPU. Use it **instead of** MA4828, never on top
  of it, and not with MA4832's no-frame path.
- [MA4844](ma4844/RESULT.md): progressive growth bounds early refusal
  cost but adds a wide race regression. Keep experimental while
  [MA4852](ma4852/PLAN.md) evaluates an already-verified root sizing hint.
- [MA4874](ma4874/README.md) qualifies one stamped composition of the
  warm and selective cold improvements. Use it **instead of** stacking
  [MA4846](ma4846/README.md) and [MA4868](ma4868/README.md). The early
  gate deliberately gives up [late-sharing reuse](ma4862/RESULT.md),
  and qualification does not imply additive latency wins.
- [MA4858](ma4858/README.md): root-hinted storage slice allocation is
  separately qualified; memory win only. It overlaps the walker used
  by MA4868, so rebase both into one stamp if selecting both.
- [MA4866](ma4866/README.md): exact size on wide v1 object descriptions
  is separately qualified. This does not alter negotiation or normal
  S3. [MA4870](ma4870/PLAN.md) measures a more ambitious compact writer;
  do not presume both savings are additive.

Any carry onto a later owner should produce one freshly computed
producer stamp and exact forward/inverse. Retain the destination
branch's standard test coverage and cadence.
