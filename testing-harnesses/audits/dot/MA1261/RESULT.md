# MA1261: complete single-pack offload performs one logical source pass

**Outcome: preserve the measured data-movement claim, not a speed claim.**
Exact MA1257 path versus stock preparation in the same instrumented
binary, separate-process signed local receiver. Four pairs per
physical geometry, 32 exact complete offload runs and follow-up
signed ranges. Upload object size, verified readback size and origin
PUT/GET counts were exactly paired.

| Native workload | Stock → one-pass logical source bytes | Median paired client alloc | Median paired complete time |
|---|---:|---:|---:|
| 0.97 MB single | 1,948,344 → 974,172 | 0.976× | 0.888× |
| 15.74 MB single | 31,488,448 → 15,744,224 | 0.998× | 1.200× |
| Two-pack bundle | unchanged 5,126,168 | 0.999× | 0.870× |
| Multipart | unchanged 39,885,352 | 0.999× | 0.843× |

The wide single lane had no dependable latency improvement and was
slower on its paired median. Unchanged bundle/multipart controls
also showed meaningful loopback timing swings. The specific result
is exactly half the measured file interface bytes on eligible single
packs; cached physical I/O and production wall time were not measured.
The initial compile-only integer mismatch was corrected before any
measurement. No further engine edits.
