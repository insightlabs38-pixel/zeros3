# MA2913 · Reuse both validated seal buffers during full index replay

Compared against the qualified reserved-row parser (MA2889).
With both the bounded raw CRC buffer and typed row scratch, genuine
two-seal DF91 reload used 15.8% less allocation (7/7), with 7.7%
lower paired CPU (6/7) and 5.4% lower wall (5/7). On the derived
32-seal repeated-sequence stress fixture, allocation dropped 68.9%,
CPU 23.4%, and wall 14.9%, all 7/7. Raw and typed independently
saved allocations, but their wall results were weaker.

All chosen frame locations, full older histories, live totals,
retained active tail and physical group bytes matched in both
ext4 cohorts. The stress fixture repeats real source groups with
new sequence headers; it is not a 32-seal user trace. No full
serving or cold-media claims. [MA2917](../ma2917/PLAN.md) tests
the guarded combined shape on both real writer geometries.
