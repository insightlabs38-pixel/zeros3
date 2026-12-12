# MA2261: Combined bounded offload patch with wider singletons and raw views
Independent patch against DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`
(engine blob `35aa81b3156f777d4d929b35fd3ea93998caff60`). Patched engine
`fbe6ef91e493457a18a4ce380b2acb938a6f34e9`. Includes the overlapping standalone
alternatives MA2240, MA2250 and MA2252; do not stack them on this patch. It
does not include the separate serving/planning bundle in MA2239.

Keep 4 MiB small-bundle and singleton eligibility bounded by the normal
single-PUT size, at most 16 bundle members, and 256 KiB retained proof data.
Raw read-index grid hashes may borrow bytes from the immutable PUT payload
while constructing the proof. The payload is not retained in the index.
Origins still independently read back and verify the full uploaded body
before stub promotion; old file-backed proofs remain the fallback.

Native checks include exact read-index bytes at offsets 0 and 838849,
one authentic nginx multi-pack group, four newly eligible zstd singletons,
and three newly eligible curl singletons plus a larger fallback. Three
families × two store clones × 32 actual signed 4 KiB requests were exact
after reopen, as were full current and archived object bytes. This is
an interoperability qualification, not a fresh whole-offload time claim.
MA2247 and MA2256 measure live heap and the wider threshold separately.
