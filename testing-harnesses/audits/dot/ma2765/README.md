# MA2765: sealed shared-reader append suffix

Applies to exact owner engine
`fdb3c553890488ad1c9da2f38c94a96513e60944`. Reapply
`sealed-append-suffix-refresh.patch` with zero fuzz. Verified
candidate engine `13e3fa27d7e60121b69927b9997b6d3d1c38ead6`;
official source marker regenerated, producer closures unchanged.

An already-open shared view reads growing authority groups from
its last valid frame. It still scans the old full range on
shrink, and never substitutes the last observed file size for the
last valid frame. No change to record bytes, seal, publisher
fences, partial-record handling or stored index format.

All MA2763 physical and absolute location digests reproduce across
the three native shapes. In a separate real-store holdout, 96
record updates were observed through another open handle, all
288 signed whole/range requests matched, and all 1,536 objects
matched after reopen/deep verify. The MA2763 speed measurements
are refresh-only, not an end-to-end signed workload claim.

Eleven focused tests and their race-detector reruns passed, including
the cross-process and signed shared-read paths. The separate B9
crash matrix passed all 33 real process-kill cuts. Both Linux amd64
and arm64 built. This is scoped qualification, not a full suite.
