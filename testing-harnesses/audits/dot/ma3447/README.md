# MA3447: a fixed 64-extent budget loses useful conservation
All normal and race recovery/digest/descriptor cases matched.
At 8 and 32 MiB, extent copies of the one-hole inputs retained
12 KiB and won all three warm pairs each. Fragmented inputs also
benefited: 8 MiB→1.59 MB and 32 MiB→6.30 MB allocated; both
won all three warm pairs. The 64-extent plan abandoned these
fragmented cases, retained full bytes, and did not show a
consistent latency advantage. Do not adopt that fixed cap.
Keep small tails on the known streaming path: 1 MiB results
across MA3442/3447 were not a dependable speed win.
MA3451 gates the optional large-sparse extent variant, retaining
dense/unsupported fallback and the original logical output.
