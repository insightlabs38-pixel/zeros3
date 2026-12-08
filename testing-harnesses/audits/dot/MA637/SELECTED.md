# MA637: PATCH_READY on the audit branch only

Selected the cache-enabled final-partial packed-reader change, not the broader MA635 candidate. Before allocating packRunReader on a partial chunk, the reader still checks the same pack snapshot and primary. For the final chunk with an enabled verified cache and no independent span, the candidate delays constructing the reader until after the cache check. On a miss, fallback reuses the captured immutable pack snapshot. The explicit test swaps published pack state between probe and fallback and verifies exact data from the old captured pack. Cache-disabled, intermediate chunks, independently restartable spans, full chunks, cache admission, retirement, primary fallback, and authentication order are unchanged.

| Diagnostic | Outcome |
|---|---|
| Warm signed-handler microbenchmark | 5,056 → 4,848 allocated B; 86 → 81 allocations on both pins |
| Final guarded source, real release histories | 307,200 measured, exact signed-handler GETs or ranges; short range allocation −3.33–3.49% on curl/nginx/jq; complete-read allocation identical to controls |
| Timing | Mixed on real corpus; report no latency/throughput guarantee |
| Disabled-cache synthetic control | 616 B / 12 allocations before and after; medians within 1% of same-run base on both pins |
| Qualification | 14 focused, seven race tests (5.378s), go vet, one-file build; no full root suite |
| Portability/format | unchanged source schema, options, data, security checks, and public behavior |

[Combined diff](from-MA632-lazy-range.patch) clean-applies to exact MA632; SHA-256 c7214cf442defe9fdc4e8d281e8a7aa944666084638014b3619f770584a009a6. Pregen 2614c35d8bfcd23831d3542654e4ea0092991bcb07ddb44f8249f8de165ae779, exact selected source 59921767815dfc44d4ef9d38890ab2952e275c8998d33f013ea51a002477305f after the ordinary producer guard rebuild. [Chain](../RECENT_DF51.md). Preserve both the paired MA636 baseline evidence and the exact guarded confirmation, rather than timing the guarded run against historical averages as a new same-run A/B. Maintainers should requalify on the active upstream after its own closure; no production ref modified.
