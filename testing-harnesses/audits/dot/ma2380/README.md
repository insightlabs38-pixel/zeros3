# MA2380: exact-generation remote span descriptor reuse

Clean candidate on integrated DF84/85. Borrow the ordinary bounded store descriptor only while its remote body is exactly the body whose sidecar describes this request; otherwise preserve the old fresh open. All existing range verification and invalidation remain. Qualification exercises a held old descriptor crossing recall, tests actual eviction, then verifies local output and a new offload generation with concurrent short reads. The measurable MA2376 result was 43–95 opens down to four, not a consistent whole-request speedup. No defaults or protected branches changed; pending native receipts.

## Qualification

Patched source `5360d746571a39dcf19cd946c075eb8afa5c75d0` on immutable DF84/85. Eight focused and four race tests passed, including exact raw/native range reads, ordinary offload/recall/collect and referred dictionaries. The new test held the cached stub descriptor over recall, confirmed it was retired, read the local bytes, collected the old object, then re-offloaded and ran 32 exact concurrent ranges in the new generation. Producer stamps, exact patch replay and Linux amd64/arm64 builds passed. No full suite or ARM execution. Patch is independent of MA2377, and does not claim every concurrent transition or whole-object speed is better. `bash ma2380/run.sh`.
