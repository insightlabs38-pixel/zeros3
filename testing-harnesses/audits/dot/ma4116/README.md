# MA4116: clean independent model range copy removal

Exact pristine DF110/111 owner aad58753eed8bee18da5e77d9fccb7a55d18a853.
A sole complete nonempty operation writes directly to its owned output;
aligned whole elements preserve all source reads and work charges.
Clipped edges still take the original scratch path. No serialized width
change, dependency policy or writer scratch patch in this candidate.

Native basis, exact whole reads, and signed model ranges after
retirement/repack all passed. Dedicated source-work charging was exact
in both selected lanes; full owner range lifecycle and producer identity
normal. Normal 4/4, race 2/2, both Linux builds and exact patch/inverse.

Prior [MA4088 direct range screen](../ma4088/RESULTS.md) measured
51.03 → 28.81 MB for the plane batch and 63.78 → 41.56 MB for XOR
with identical referenced offsets and charges. These numbers are not
the allocation of the signed workload and are not assumed additive
with the independent [writer reuse patch](../ma4114/README.md).
