# DF99/100 audit portfolio

Read-only owner: `5e63f63e392cd29ea519ed6fa4024cfd0423af98`,
engine `be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9`.
[MA3306](ma3306/README.md) attests 369 root inputs and focused
normal/race plus both architectures. Publish only to audit/dot.

| Optional independently stamped patch | What was verified |
|---|---|
| [MA3309 shared-page scratch](ma3309/README.md) | Exact page bytes, stored descriptors and abrupt recovery; 3.18→1.89 MB allocated on 16k warm entries in MA3307. |
| [MA3310 online T0 capture](ma3310/README.md) | Preserve later pins, zero-length parts and graph/memo results; move captured pack roster outside writer locks. |
| [MA3311 compact authority ring](ma3311/README.md) | Qualified ordinary/race and both builds; same 110 required digests without 32 full finished steps or their payloads in MA3308. |
| [MA3321 absent prune memo](ma3321/README.md) | Avoid only the throwaway digests when the memo is absent; normal/race, recovery and both builds. |
| [MA3322 streamed prune frames](ma3322/README.md) | Exact bytes, malformed later-frame and checkpoint interruption recovery; bounded serialized staging. |
| [MA3324 transaction predecessor](ma3324/README.md) | Replaces frame-sized suffix backing with a detached 32-byte witness; byte/readback, shared-open and seal controls. |
| [MA3325 signed commitment scratch](ma3325/README.md) | Exact short/multiframe wire sizes, native signed equivalence and failure cases, with smaller scratch for short requests. |

Do not stack producer stamps. Earlier owner's remote planner
[MA3302](ma3302/README.md) remains a separately qualified option
on its stated owner. It intentionally preserves the no-stub wait
guard; MA3300 is not selected.

Research holds: [LR901](lr901/README.md) guarded Gear scanning
slowed ordinary fragmented inputs, although [LR902](lr902/README.md)
found a real padded disk-image scanner win. [MA3307](ma3307/README.md)
did not establish a dependable fixed-writer advantage.

[Recovery](run-tools/DF97-98-RECOVERY.md) documents exact file
verification and the latest-owner resumable native queue.
