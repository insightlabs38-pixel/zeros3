# F39 actual native partial-page cache economics
Equal byte-charge derived LRU (native 192B per entry) for exact original whole reconstructed pages versus compact command frame only when it is smaller, both admit after actual partial native page preparation/encode. Compact hits reread canonical values from the actual native Parquet recipe/component getter, verify frame plaintext/output SHA, regenerate native page, and compare actual requested byte range. Compact miss includes native command capture, compression and independent admission proof; no free prebuilt frames. Three real Arrow corpora, actual partial-segment sequential trace and mixed localized/whole-file point trace, 16/64/128KiB, balanced repeated arms. Count exact component fetches and byte lengths, wall and cache hit/miss. Test-owned native telemetry only, bounded reference cache not native default. Getter is genuine component identity validation in memory; no device/provider throughput claim.

## Result
# 1019 — actual native partial-page cache economics, mixed/held

All 72 actual cache arms (3 real corpora ×3 equal byte budgets ×2 actual partial-page traces ×2 arms ×2 repeats) passed complete native Parquet file proof and exact requested original slices. Direct exact page memo versus compact command frame when smaller, with real native pagePrep canonical component fetch on compact hits and full frame capture/compression/admission verification on compact misses; same 192B entry charge. Actual component getter verifies full SHA in memory. No production caching, device or provider claim.

The compact cache wins precisely where it increases the number of cacheable hot pages, not merely because frames are smaller:

| Corpus / trace / equal budget | Direct hits / requests | Compact hits / requests | Native component bytes direct → compact | Wall median direct → compact |
|---|---:|---:|---:|---:|
| fresh Go q7 mixed 16KiB | 33/240 |165/240|40.60→26.75 MB|597→123 ms|
| fresh logs q9 mixed 16KiB |24/240|87/240|18.18→18.10 MB|797→468 ms|
| large earlier Brotli mixed 16KiB |207/240|207/240|3.13→6.75 MB|31.3→32.5 ms|
| fresh Go q7 mixed 64KiB |209/240|209/240|7.02→17.48 MB|31.2→74.3 ms|
| fresh logs q9 mixed 64KiB |227/240|227/240|1.12→16.76 MB|38.9→114.2 ms|

All sequential arms at budgets16/64/128KiB slower (no increased hits), sometimes severe due compact admission CPU and canonical body re-fetch. At 64/128KiB mixed, no additional cache hit from compact and all three corpora slower. At 16KiB mixed, near-capacity Go and logs showed real improvement; exact full request proof maintained, but wall variable and this is a bounded test LRU, not actual native repReadCache policy or whole process memory. Universal compact page memo is rejected. A possible selective successor detects recent eviction/re-admission before compression, so sequential first touches and ordinary cache-contained workload stay direct; test real shifting and nonlocal controls under equal cache+ghost budget. Separately, a persisted compact sidecar can still be valuable as cold replay material (1014/1017) independent of volatile page memo.
