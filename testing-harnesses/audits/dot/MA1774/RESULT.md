# MA1774: guarded streaming totals for the flat manifest directory

DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Apply the adjacent engine patch with `patch --fuzz=0 -p1`.

For the ordinary flat manifest directory only, aggregate byte and file totals in bounded batches without sorting directory entries. The short path opens the directory without following a leaf link, and accepts its result only while the named directory still agrees with the open file's identity and metadata. Nested layouts, unusual roots, observed changes and unreadable batches use the original walk. This preserves the existing walk for edge cases rather than changing the generic recursive walker or replacing manifest verification.

[MA1773](../MA1773/) measured a stable 4,096-file leaf at 5.29→3.13 ms with 2,573,872→1,107,560 B allocated. This is enumeration only. The clean DF79 patch exercised actual native store manifests, nested/root-link fallback, exact stats and reclaimable counts, clean-store verification, five focused/four race checks, producer identity, and both Linux architecture builds. Do not treat the directory guard as an arbitrary filesystem snapshot.
