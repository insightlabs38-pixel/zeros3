# MA1143: preallocate from the existing stat on cold root reads

**Advance to standalone qualification.** 864 exact signed 4 KiB GETs per build, using actual packed Concat roots at 128, 2,048 and 8,192 refs, purging only the engine's root/wrapper cache between requests. Six counterbalanced rounds of 24 responses per arm. Byte-limit, shrink/growth and terminal read-error tests, deep Verify and no-fallback guard passed in ordinary and race builds.

| Root refs | Median ordinary allocated bytes per 24 responses, stock → reserved | Ordinary paired allocation range | Ordinary paired CPU range |
|---:|---:|---:|---:|
| 128 | 9.28 → 9.13 MB | 0.919–0.984× | 0.737–1.102× |
| 2,048 | 15.48 → 13.73 MB | 0.886–0.887× | 0.800–1.051× |
| 8,192 | 37.16 → 28.34 MB | 0.757–0.772× | 0.503–0.927× |

The size guard keeps roots outside 4 KiB–4 MiB on the existing path. The parser, checks, format and old read limit remain the same. Allocations include signed HTTP response processing, not retained heap. Large-root CPU improved in all ordinary pairs but by a variable amount; no cold-disk or general latency claim. MA1145 removes the experiment toggle and independently checks the standalone artifact.
