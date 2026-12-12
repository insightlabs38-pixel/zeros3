# MA2409: interaction check for the two exact optimizer memory patches

Compose only MA2403's contiguous member slab and MA2404's partition-local snapshots on the same DF84/85 pin. The second relies on ordered unique partitions; the first independently preserves exactly that sequence. Generate both from the immutable source, restamp the producer once and reapply the exact resulting patch. Replay both standalone checks together with true optimizer paths (multi-base including minimum-gain rollback, external dependency release, signed ranges, and stored-record outcome controls). Race and build on the combined source. This is a compatibility test, not a new A/B or an additive speedup claim. Excludes the exploratory MA2405 helpers, adaptive resident layouts, and multipart work.


## Result

Producer-stamped combined blob `00b690139152792b65e9e3e7c2f088f77c54ffce` on the integrated DF84/85 source. The patch reapplied exactly. Eight focused checks and four race checks passed, including exact part membership and optimizer outcomes, serialized record equality, multi-base rollback, the independent release case and existing signed compiled reads. Linux amd64 and arm64 CGO-free builds passed. This patch does not include any subsequent experimental policy or change any stored format; no additive performance estimate or full root suite claim.
