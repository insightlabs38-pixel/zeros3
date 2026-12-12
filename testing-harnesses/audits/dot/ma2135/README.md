# MA2135: read only the unindexed authority tail

Pinned DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
When an active authority group has grown, start reading at
the last already-indexed frame boundary instead of rereading
the ignored prefix. The same frame parser checks every new
frame and reports absolute file offsets. A bounded sized read
keeps allocation to the needed window; oversized windows and
unexpected size changes retain a conservative fallback. No cache,
format, frame validation or winning-generation rule changes.

MA2131 measured 1.36 MB to 2.1 KB allocated per direct refresh
on the larger active group. MA2132 proved exact native addresses
and records across rollover. MA2134 validated all 672 signed
responses; the larger dirty cohort allocated roughly 1.44 MB
to 44 KB after an append. Stable-route allocation was unchanged;
this does not promise a general GET speedup.

Qualified engine: `0b5088951727e8b8e207e903ea0ea79c25df2112`.

Seven focused and five race groups passed: exact real rollover,
grouped and legacy compatibility, concurrent grouped operations,
exact release proof and 54 signed lifecycle responses. Fresh pinned
application and both Linux builds passed.
