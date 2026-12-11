# MA1236: clipped scan slabs with the original charge

**Outcome: portable stand-alone candidate.** Keep the original 4 MiB charge and existing full scan window, but lease a pooled 128 KiB / 512 KiB / 2 MiB slab for a clipped payload when the smallest fitting class is smaller than the configured window. Full and custom smaller windows use the incumbent pool, with its existing size check. A clipped buffer is returned to its own pool only after cancellation/join. The admission limit, origin ranges, fallback, producer keys and encoding stay unchanged.

Pinned DF69/70 `08fcb4bc81baa544ca6de6cd497847a66afe47a3`. Zero-fuzz patch reconstructs source SHA-256 `caa6e2a5d4b0293a23f94bf2b6a80b112f4d8048cdd982a603500db5d586fcb0`. The same eight native test groups pass normally and under race: class boundaries, three actual recalled packs including leased 2/4 MiB controls with 36 exact signed post-reopen ranges, producer identity, DF55 recall, seek/cancel, forward reads, charge bound and deep verification. Linux amd64 and arm64 no-CGO builds on Go 1.27.0 pass.

[MA1231](../MA1231/RESULT.md) isolated the live-buffer reduction under short/medium simultaneous scans. This port does not claim idle GC-pool retention, throughput, or stronger admission, and it does not include the actual-charge candidate.
