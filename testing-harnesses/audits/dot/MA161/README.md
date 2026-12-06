# MA161: Exact bucket-run counts during V4 page proof

**Selected for reuse, not landed in the engine.** The previous loop owns a
fresh temporary string for nearly every object row. Within an already ordered
page, combine a contiguous run with the same bucket prefix in a local counter;
flush at a different prefix or at page completion. The independently tested
alternative owns one string per run but looks up the map for every row. No
new file fields, flags, unsafe aliases, or changes to digest/CRC/order checks.
Counts are published only by the existing successful proof path. Worker
partitioning, history payloads and first/last key fences are unchanged.

| Workload | Baseline → selected median alloc | Ratio of paired time |
|---|---:|---:|
| Page-only, 60k one bucket | 480,544 → 3,056 B | 0.659× |
| Page-only, 60k across 96 with history | 487,240 → 10,568 B | 0.776× |
| Page-only, 9k tiny buckets | 945,816 → 945,816 B | 0.910× |
| P2 whole proof, 60k one bucket | 1,102,992 → 598,144 B | 0.896× |
| P4 whole proof, 60k one bucket | 1,336,112 → 894,928 B | 1.010× |
| Actual warm SharedOpen, 4,200 objects | 7,914,568 → 7,901,036 B | 1.032× |

Whole-proof timing varied; P4 history-heavy was 1.058×. Real startup verified
the same 328,225 byte checkpoint digest and object payload. The reason to
keep this small candidate is substantial allocation reduction on repeated
bucket names, not a claim of generally faster startup. All counts and row
totals matched directly. See raw logs for individual runs.
