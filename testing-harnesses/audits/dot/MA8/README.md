# MA8: served manifests, cache mechanics and journal

**EFFECTIVE.** Read source lines 13994–15991, from served-manifest lookup through journal tail quarantine. Tested Q1 source: `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`. Four independent candidate patches; no on-disk or production defaults changed.

| Lane | Native local finding | Disposition |
|---|---|---|
| Binary manifest directly to served rows | At 16 / 1,024 / 16,384 chunks: paired median −65% / −83% / −84%; 61 / 3,085 / 49,165 allocations become 11 in each case. The 16,384 case used 3,670,796 → 655,921 B/op. JSON control stayed allocation-equivalent; noisy wall. | PATCH_READY for integration qualification, **binary format only** and only on parse/cache miss. |
| Cache CLOCK cold eviction | Avoid atomic RMW under the shard's already-exclusive lock: median −8.1% cold, +0.2% referenced; ranges overlap zero, no allocations saved. | NO_BENEFIT for adoption; retain negative. |
| JSON lowercase nibble guard | At 16 / 1,024 / 16,384 chunks: −4.4% / +8.1% / −0.5% paired; allocations unchanged. | NO_BENEFIT; don't stack with binary. |
| Default journal writer's bounded scratch | 4 / 32 / 128 frames: 224 / 1,792 / 6,784 B/op → zero, 1→0 allocation. Paired medians −7% / −11% / −23%, but all ranges include no gain on this filesystem. Grouped path already allocates zero; no meaningful time change. | PROMISING_NEEDS_VALIDATION; one retained buffer, up to 64 KiB, per default journal. |

## Review and contract
- Served projections, JSON scanner, normalized metadata, key digests, cache fill/eviction and replay boundaries reviewed. Binary shares the canonical structure, field, UTF-8, and raw row digest validation. The caller's manifest checksum, read fences and cache key remain untouched.
- Journal payload schema, group geometry and checksum chain, callback lifetime, rollback, watermarks and tail discard reviewed. Frame scratch is owner-only under the journal mutex, never referenced after synchronous WriteAt, and reused without changing write, CRC, sync, poison, watermark or quarantine decisions.
- Re-reading watermark headers and limiting startup watermark reads looked lower impact than the hot path. Group-replay buffer growth and streaming tail quarantine are recovery/large-batch ideas, not measured gains. Do not change recovery semantics based on their estimated allocations.

## Qualification and limits
- Go 1.27.0, Linux/amd64, EPYC 9V74, GOMAXPROCS=4. Five interleaved matched repetitions per case; short runs and one local filesystem only. Benchmarks use native components, not signed request latency, power-loss testing, or an end-to-end throughput claim.
- Exact canonical served representation and offsets at 0–16,384 refs for binary and JSON; existing binary golden, bounded cache and manifest integrity tests on each parser/cache build. Binary is opt-in; no signed native-load benchmark was timed.
- Default/grouped journal replay matched all 80 ordered batches and on-disk SHA-256 exactly on base and variant. Existing default rollback/ack fail handling and grouped sync/replay/feature/golden tests passed. An existing optional benchmark was SKIP. The initial fixture preflight lacked the required grouped file header; fixed the harness, not the engine or the correctness criteria. No full suite or race run.
- All four patches applied to an independent checkout and reproduced the tested source bytes exactly.

[Raw](raw/) · [Patches](patches/) · [Native drivers](code/). Reproduce with `bash code/run.sh REPO /path/to/go FRESH_SCRATCH` and `bash code/run-frame.sh REPO /path/to/go OTHER_FRESH_SCRATCH`, retaining the specified Go version.
