# MA1360: qualify adaptive LIST read order under an explicit small FD cap

Independent patch on integrated DF71/72. The default descriptor
cache bypasses grouping. Small configured caches (4–32) and
pages of at least 256 rows qualify only if both middle and front
windows show more distinct packs than the cache can hold.
Internal reads may follow pack/offset order, but values and
errors are consumed in original key order. Verified manifest
reads are unchanged and at most one successful descriptor is
retained between items in the grouped arm.

MA1357 measured 4.66 → 3.33 ms and 1,000 → 40 opens on
the low-cache signed holdout, with byte-identical XML. Default
and clustered cases did not group. MA1359 and this qualification
held exact signed pages across actual locator swaps and pack
retirement. No cold-device or default-cache speed claim.

Ten focused groups passed normally and under race, including
active maintenance, URI encoding, pagination, delimiters,
compact manifests and producer identity. Linux amd64 and arm64
built, producer keys stayed unchanged, and the published
patch reconstructed the exact tested engine with zero fuzz.
