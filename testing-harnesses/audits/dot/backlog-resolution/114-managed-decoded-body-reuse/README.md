# DF111-I2: actual managed DEX range reuse and decoded-body cohort

Independent DF135 owner 6a8f18084021014b79f5b379c56c77554baa746e / engine 09f279f0e8ef237400e423185b922abaf96ff9e2. The previous DEX/CLR derived-stream experiments show storage/first-read tradeoffs. This pass tests the related existing managed-representation read path on actual native publication, rather than assuming independent replay cost from codec theory.

Ingest all eight pinned official F-Droid DEX files from [unit111](../111-derived-dex-stream-base/README.md). Actual archive optimizer and placement adopt all eight as managed native DEX authoritative representations without a selection bias or forced mode. Close/reopen and deep verify. The two ~7.85MB Loop versions are used for repeat/adjacent/alternating 4KiB ranges. Every native read returns exact source bytes. Compare disabled window cache with fresh 2MiB/32MiB native window caches for each 12-request controlled trace, then a deliberately short-lived experimental exact whole-body cohort charged to 16MiB (both actual Loop versions fit). The cohort materializes each immutable test manifest once with the real native whole reader and independently checks its full SHA-256, then serves only the exact in-cohort slices. It is not a production or persistent cache and does not change existing read verification semantics.

| Native budget | Same 4KiB CPU | Adjacent 4KiB CPU | Alternating two roots CPU |
|---|---:|---:|---:|
| Off | 6.60 s | 6.39 s | 9.62 s |
| 2 MiB | 0.51 s | 7.62 s | 5.90 s |
| 32 MiB | 0.36 s | 6.66 s | 6.26 s |

Native cache reuse handles the exact repeated region (11/12 span hits) while adjacent and alternating distinct ranges observe 0 hits across 12 requests, even at 32MiB; only 1–2 span blocks are kept. A test-only fully verified two-root cohort uses 15,709,620 output bytes and 1.23 s process CPU for the same alternating trace, versus native 6.26 s at the 32MiB budget. The native cached same-region case is far cheaper in memory (one ~4KiB block) and does not need a full output cache. Native uncached alternating timing was particularly noisy, so keep fit/native cache comparison and repeated exact-window control as the decision evidence.

This does not establish how often real production workloads repeat distinct nearby managed ranges, how much concurrent replay-cost demand exists, or whether the source closure remains unchanged between requests. The test-only cohort is a single controlled group over immutable locally owned manifests, not a public-server cache policy.

## Disposition

Held as promising exact in-cohort work sharing, not a native retained decoded cache. Target adjacent/strided repeated accesses to expensive managed bodies only if actual demand plus full-output cost justify the aggregate memory; same-window native reuse already works. A native candidate must preserve the current authenticity/freshness contract, exact manifest and publication generation binding, all-reader and close cancellation, bounded outstanding output and retirement ownership. Do not replace fresh validation with cached trust. An in-flight or explicitly scoped independent proof lifetime needs separate implementation and qualification.

Reproduce with native pinned owner, original exact DEX corpus from unit111 and both test files, ZEROS3_MANAGED114_ROOT, TestBacklogManaged114. Initial fixture build unused import failure retained; corrected native result PASS. No cumulative work.
