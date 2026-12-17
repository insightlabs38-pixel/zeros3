# Audit checkpoint

- [Current cumulative patch](consolidation-df124/df124-consolidation.patch) and [byte-exact replay](consolidation-df124/replay.log) from DF124 `f6020da0439d4ae0cfb017bd66b943afba88cefd`.
- [Multipart-only journal debt](consolidation-df124/checkpoint-multipart.md) qualified with focused ordinary, ext4 race, original cuts and both Linux builds. Last implementation `0783d062c45b808f418adeea868a4a7409053c6d`; engine `e84fd24ea7f770345b701e1f49ae3a06e3c8c671`.
- Continuing with the independently reproduced bucket-only case, multipart LIST and checkpoint capture cost; only accepted changes go in the cumulative patch. [Research ideas](IDEAS.md).
- Initial consolidation fast and strict retire-all passed. Native authority persistence-loss proof was blocked by host child tracing. The resumed revision has not had combined qualification; run unchanged gates at the next major stopping point.
- Publish only to `audit/dot`; keep all upstream and Duet refs read-only.
