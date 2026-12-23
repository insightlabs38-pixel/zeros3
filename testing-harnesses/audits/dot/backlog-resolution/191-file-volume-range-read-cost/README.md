# 191: Native read economics of a range-backed volume reference

Independent DF143, follow-through to 181's file/block sharing space model. No new volume format. Build actual source object with native CDC, one native fixed-block volume of the same 16MiB, and a second sparse volume containing only 256 scattered 4KiB replacements (249 distinct blocks). An exact reference reader routes changed ranges to native sparse-volume ReadAt and unchanged contiguous ranges to the existing verified source-object range read, copying results into the output. This exercises both authentic native verified paths and keeps the source file rooted, but the overlay selection is reference code rather than native typed persistent map.

Two real families, CLDR/CRD and ELF. Both fixed and reference full volume read agree with exact expected bytes after reopening. Two interleaved rotations each of 4,096 random 4KiB reads and 128 sequential 512KiB reads, equal offsets and data, warmed actual paths; every timed read compared exactly. Native Verify(true) passes. Nominal source chunk bytes are calculated outside the timed code from actual native CDC ranges touched by reference reads; this counts logical complete source chunks, NOT actual disk/network bytes, because existing verified cache and coalescing may avoid underlying reads.

| Data / read | Fixed / reference median wall | Fixed / reference allocated bytes | Nominal source chunk geometry / requested bytes |
|---|---:|---:|---:|
|CLDR random4KiB|28.30/40.02ms|7.26/36.08MB|57.87x|
|ELF random4KiB|33.09/30.19ms|6.61/34.08MB|31.34x|
|CLDR sequential512KiB|80.97/45.74ms|8.97/87.91MB|4.73x|
|ELF sequential512KiB|78.69/37.49ms|9.02/86.51MB|2.85x|

On warmed sequential reads current native range path is 1.77–2.10x faster despite much larger transient allocation; cache and coalesced native CDC reads dominate. Random wall is mixed/noisy and allocation 5x; logical complete-chunk overfetch 31–58x reveals a serious cold/random risk. Sequential warm allocation roughly 9.6–9.8x because the current source-range helper creates intermediate output buffers, so a native extent reader should write directly into destination with verified cache lifetime and group adjacent ranges in one physical reader rather than materialize each span.

Held as a representation tradeoff, not a drop-in volume format. The combined 181+191 evidence favors file-shared sequential or mostly immutable volumes with a native small-block overlay or selective materialization for random hot regions. Actual cold local and shaped remote evidence, full underlying chunk verification, physical overfetch, partially-live retention and cache budget must guide adaptive representation. Do not sacrifice exact chunk proof for partial byte reuse. Code retained; no cumulative work.
