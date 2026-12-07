# MA283: bound backup verification payload scratch

**EFFECTIVE on verified local-loopback transfers.** Raw remote packs need the streaming SHA and length, not the payload's last megabyte. Their verifier now hashes the signed whole-object GET directly. A bundle still verifies the full stream and its exact trailer, but retains the last at most 1 MiB in a ring rather than allocating and periodically sliding a larger slice. A wrapped footer or trailer copies only the requested suffix. Every transport attempt creates fresh SHA and scratch state, as before.

| Loopback GET, 20 calls per arm, 7 paired rounds | Heap bytes / GET old → new | Median new wall / A/A |
|---|---:|---:|
| Raw 48 KiB | 146,391 → 43,819 | 1.095× / .928× |
| Raw 1 MiB | 5,011,554 → 47,167 | .550× / .981× |
| Raw 4 MiB | 10,372,168 → 47,286 | .575× / 1.012× |
| Bundle ~48 KiB | 146,401 → 101,254 | .778× / 1.071× |
| Bundle ~1 MiB | 5,014,961 → 1,096,108 | .533× / .835× |
| Bundle ~4 MiB | 10,375,575 → 1,096,758 | .656× / .989× |
| 1 MiB trailer including footer | 5,013,178 → 2,147,337 | .788× / .997× |

The heap metric includes same-process HTTP client and server allocations, not peak RSS. Small-transfer timings were noisy; the result does not predict remote network speed. This keeps request counts, full-byte SHA and length checks, retry behavior, exact trailer window, JSON/membership decisions, and error ordering. Synthetic GET responses are local; no write, registry update or production traffic.

Two nearby opportunities are separate: the member cross-check is quadratic in wide trailers (MA284), and the artifact inventory is parsed twice, once before trusting any path to examine. Any inventory simplification must retain that precondition and account for the lifetime of the authenticated bytes, not collapse the steps into an unchecked path walk. No inventory or restore format change here.
