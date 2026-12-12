# DF82/83 verified remote-read and offload work

Read-only `research/next` baseline `0796cc9ed88035b0f0ab2eb330faddd6a65dd936`, engine `649a7525f33c60466fbab33a24e5dac106814c97`. These are `audit/dot` artifacts, not deployed defaults. All service tests use a loopback endpoint. Linux arm64 was cross-built, not run.

| Ready to review | Evidence |
| --- | --- |
| [MA2332 compact sidecar directory](ma2332/README.md) | 52–57% less parsing allocation, 16–22% less lookup CPU across eight real sidecars. Exact signed replay did not move fewer remote bytes. |
| [MA2334 verified slice borrowing](ma2334/README.md) | Exact clean phase test MA2337 saved 4.6–7.7% backend bytes across mixed phases, with some larger first-return whole waves. Preserves incumbent whole capacity. Fixed reservations do not. |
| [MA2340 exact constant-time LRU](ma2340/README.md) | Preserves eviction order. MA2339 repeated-short wall fell 5–14% with 2,048 preloaded aliases; rotated and whole were mixed. |
| [MA2344 optional reader bundle](ma2344/README.md) | All three reader changes together, 9 focus/4 race and both Linux builds. MA2346 did not reproduce the initial cold whole-read outlier. Do not add their measured improvements. |
| [MA2347 one-arena sidecar writer](ma2347/README.md) | Same sidecars, 40–57% less builder allocation on two native pack families and 26–29% fewer ReaderAt calls. Independent of reader changes; no full offload throughput claim. |

## Current follow-ups

- [MA2351](ma2351/README.md): real multi-pack layouts; 9–11% lower process CPU with 24 selected IDs out of 216, exact order and cohorts. Broad timing near controls.
- [MA2354](ma2354/README.md): binary liveness removes a binary-to-hex-to-binary round trip. Exact plans with an actual kept inline metadata pack; 25–28% lower allocated bytes. [MA2357 clean two-call patch](ma2357/README.md) passed focused and race checks plus both builds. MA2359 tests the more aggressive targeted metadata lookup on real resident/persisted locators before considering it.
- [MA2353](ma2353/README.md): bounded benchmark client reduced its own allocation and clarified LZRC CPU; not an engine speedup. [MA2352](ma2352/README.md) fixed-width trees and [MA2355](ma2355/README.md) overlap copy not selected.
- [MA2358](ma2358/README.md): whole-record prefetch bypass of a discarded partial-read index result, signed A/A and partial controls staged. No result until native receipts.
- [LR722](lr722/README.md), [LR723](lr723/README.md) and [LR724](lr724/README.md) document primary implementation and recent storage studies with stated applicability.

## Recovery

[The recovery procedure](run-tools/REMOTE-RECOVERY.md) was tested from Git into an empty directory with 350 source blobs and 43 audit files. MA2328 pins both public fixture tarballs. Recover source and exact experiment scripts before retrying; for a completed stage retain source/command receipt and raw checks instead of redoing it.

## Further remote fixes

- [MA2368](ma2368/README.md) qualifies sparse metadata lookup plus MA2357 with a 128-manifest cutoff. [MA2366](ma2366/README.md) contains the seven-pair holdout and [MA2359](ma2359/README.md) the dense regression control. Preserve the dense fallback; offload is still verified from a full live scan.
- [MA2361](ma2361/README.md) isolates an eligibility hint after root retention. [MA2364](ma2364/README.md) verifies the automatic prototype, and [MA2367](ma2367/README.md) qualifies the clean port with an actual snapshot root.
- [MA2365](ma2365/README.md) isolates wasted whole-prefetch planning separately from needed native dictionary sidecar loads. [The clean MA2370 patch](ma2370/README.md) passed focused, race, and both build checks; do not bypass native dictionary verification. [LR726](lr726/README.md) models the admission tradeoff for dictionary-only first touches.

- [MA2371](ma2371/README.md) now verifies automatic hint release with actual online placement passes and exact surviving bytes.

## Compatibility on integrated DF84/85

[MA2377](ma2377/README.md) is the separate three-area bundle regenerated on read-only `1e8387833974f850320e4300b07b1a7cdcfc0d91`, engine `2c3f5c89579a6155faf6cfce667ff9c952576f7e`. Nineteen focused and six race tests plus both builds passed; the independent earlier-pinned patches above also remain valid for their own source. None of the later speculative prefetch/descriptor/cache candidates is in that bundle.

[MA2380](ma2380/README.md) independently qualifies same-generation descriptor borrowing on that DF84/85 pin. MA2376 is the signed A/A test showing fewer opens, mixed CPU, and unchanged backend transfer. Recall/collection/re-offload are in the clean lifecycle proof; this is not bundled into MA2377.
