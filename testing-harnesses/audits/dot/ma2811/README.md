# MA2811: stop copying the segment index just to append its footer

Independent from the ordinary pack builder. The active segment
sealer creates an exact-capacity index and appends a 64-byte
footer, reallocating and copying the whole index. Reserving the
footer space upfront leaves the single-write/sync sequence intact.
A separate slab trial streams the tail, changing write granularity.

108 native active-segment replays across format V1/V2 and
16, 4,096, 65,536 real archive slices. All three arms produced
byte-identical sealed packs and parsed rows; all 864 signed
post-reopen responses matched source bytes.

- At 65,536 records, reserve saved 4.26 MB temporary allocation
  (44%) in both formats; wall 0.879/0.917×, based on six pairs.
  At 4,096 records the allocation saved was ~262 KB, with mixed timing.
- Streaming saved ~7.62 MB (80%) at 65,536 rows, but its timing
  did not improve consistently beyond reserving. It also needs
  separate partial-tail/crash recovery qualification.

Prefer the small capacity fix. Preserve the slab as an experiment,
not a production default. No index, digest, or on-disk size change.
