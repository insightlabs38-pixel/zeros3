# MA2962 · Qualified shared regroup validation

Existing regroup still validates CRC, form, shape, sizes, digest
and representation roots with the same parser as owning decode.
Only this validation caller stops materializing sketch/base/piece
arrays. The standalone patch includes MA2951 scratch, not MA2963
or the two-pass prototype.

Twelve focused groups passed normally and under race: 144 exact
signed ranges per phase, two abrupt-process restarts, real pin,
delta and representation paths, and independent owning decode
parity. Exact patch reapplication, unchanged producer closures
and both Linux builds passed.

Owning-decode control, stock vs same-parser version: paired
CPU 0.983× (real one-piece), 0.946× (canonical 64), 1.002×
(canonical 512), near-identical cumulative allocations. The
normal-only timing is not an HTTP benchmark. The
[MA2959 regroup experiment](../ma2959/README.md) saved 31% of
allocation on the retained wide lane. MA2964 measures interaction
with reusable output scratch before selection.
