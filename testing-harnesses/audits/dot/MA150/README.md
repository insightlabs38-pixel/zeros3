# MA150: build the same verified sidecar with less temporary work

The selected constructor reuses input scratch, uses the tested validation-only
block geometry path, writes the exact directory into the final byte buffer,
and avoids reading headers solely to find dictionaries when none can be
present. The full pack SHA, raw-record digests and restart-table checks
remain intact; every generated block digest and emitted wire byte matched.
The user-facing wire, cache policy and paths do not change.

| 128-record lane (page-cache file) | Allocated B/pack, original → selected | Allocations |
|---|---:|---:|
| Short-only | 58,204 → 58,136 | 23 → 21 |
| Raw | 188,956 → 180,824 | 49 → 32 |
| Restartable DEFLATE | 282,076 → 215,864 | 815 → 162 |
| Mixed raw/DEFLATE | 341,604 → 295,496 | 561 → 119 |
| Long records | 265,152 → 174,872 | 815 → 161 |

Matched file ratios for raw/blocked/mixed/long were 0.999×/1.002×/0.988×/1.012×;
these do not establish a wall-time win. Initial fixed-order runs varied much
more. This is a production-constructor heap/read-count win, not a reduction
of on-disk bytes, WAN GETs, or full offload time.

On the distinct 43-record DEFLATE fixture, local ReadAt calls fell 181→138.
The real cited LZRC dictionary stayed at 307 calls and produced the same
61,242-byte index. On loopback, the native offload/recall and authenticated
raw, restartable DEFLATE and LZRC span tests passed. Individual arms,
same-file timing controls and negative results are preserved.
