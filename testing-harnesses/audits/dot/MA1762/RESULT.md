# MA1762: bounded snapshot reads for wholly grouped authority status

Pinned DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. This patch changes the `authority status` CLI's metadata read path, not serving GETs, full storage stats, compaction policy, or a format.

Revalidate that all listed identities match the grouped winner set; capture the needed descriptors under the group lock, then sort and read exactly contiguous verified frames without holding that lock. The route is per-report: 96–8,192 keys, at most 32 group descriptors and 16 MiB of captured group file size, and a 64 KiB read buffer ceiling. Mixed/legacy, small, oversized, and failed captures use the existing report loop over the original enumeration. Frame, decoded identity, and ordinary error behavior are preserved; all duplicated handles close before fallback.

In the targeted 640-record dense fixture, complete exact status took 0.913→0.483 ms and allocated 663,640→349,464 B. Mixed and small fallback had identical allocated bytes; the artificial many-group limit added about 0.036 ms and 32.9 KiB before fallback. [MA1763](../MA1763/) confirms the larger scale; [MA1760](../MA1760/) proves file lifetime in a controlled replacement sequence, and [MA1764](../MA1764/) checks returned handles under concurrent readers and FDs-over-limit fallback.

Five focused checks, four race checks, normal appends during status, both Linux architecture builds, exact zero-fuzz patch and producer stamp. Apply the adjacent patch against the pinned engine with `patch --fuzz=0 -p1`. Separate review branch only; do not apply on top of an independently stamped audit patch without rebuilding the producer stamp.
