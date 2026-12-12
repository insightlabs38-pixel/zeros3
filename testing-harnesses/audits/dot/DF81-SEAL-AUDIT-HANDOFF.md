# DF81 sealed journal work

Base `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Apply the
[MA2128 sealed scratch bundle](ma2128/) to pristine DF81; it
includes [MA2123](ma2123/) and [MA2127](ma2127/) under one stamp.
Separate [MA2118](ma2118/) covers authority reader, journal
binding, and source digest. Don't stack their stamped patches.
Regenerate source identity once if combining on another line.

* [MA2120](ma2120/): all 40 sealed-writer output files and
  descriptors match exactly. Small staged verifier allocation
  fell 41%. Outer digest folding did not win large timing.
* [MA2121/22](ma2122/): real warm shared-open allocation fell
  45% in the small case and 11% mixed with per-worker buffers.
* [MA2124](ma2124/) found 48% extra allocation under chronological
  growth; [MA2125/26](ma2126/) removed the edge with independent
  worker scheduling. No established cold-device timing result.

## Offline research only

[LR678](lr678/): no allocated saving coalescing normal-floor
seals; wide older cursor anchors get slower. [LR679](lr679/)
saved 48.5% in a tiny-seal fixture via paired copies, but
[LR681](lr681/) found zero pairwise disk savings on four public
release source cohorts. Native 256 KiB reframing saved 42.4%
allocated history there and preserved old cursor checks. It rewrites
the physical representation with the same wire format; keep it
out of automatic maintenance without matching floor/anchor evidence.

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

[MA2145](ma2145/) includes the [exact-size active-group open](ma2142/)
with MA2137 and an oversized fallback control. Use as a single bundle
instead of stacking. Compaction scratch and placement experiments are
not included. See [LR685](lr685/) and [LR687](lr687/) for the copied-bytes
versus occupied-space tradeoff and the no-boundary-crossing control.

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
