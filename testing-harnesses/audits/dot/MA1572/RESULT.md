# MA1572: independent native frame-size holdout

DF71/DF72 engine `7f46a23d99a45afe261c205eeb7067023cfeaf32`.
Actual 64 and 16 KiB cold repacks and verified offload to a loopback
S3 endpoint. Holdouts: libpng and jq release tar streams, the Go
compiler ELF text section, and an already-compressed FFmpeg archive.
Three interleaved pairs, cache disabled or 64 MiB, each lane opened
separately. Pack allocation measured before offload; 1,200 signed
responses matched exact bytes and status. Counts include drained
prefetch; timing ends with the response, before the drain.

Allocated cold packs: 4,956,160 -> 5,095,424 bytes (+2.81%);
104 -> 103 native records. Ratios below are 16 KiB / 64 KiB.

| Lane | Remote bytes (64 -> 16 KiB) | GETs | Paired wall ratios | Paired CPU ratios |
|---|---:|---:|---|---|
| No cache, 4 KiB | 980,842 -> 562,741 | 65 -> 65 | .629 / .797 / .550 | .663 / .823 / .551 |
| No cache, 64 KiB | 1,444,113 -> 1,239,285 | 50 -> 50 | .681 / .900 / .788 | .676 / .921 / .814 |
| No cache, whole | 4,752,481 -> 4,890,712 | 6 -> 6 | .792 / .824 / .947 | .948 / .966 / 1.084 |
| Cache, 4 KiB | 1,081,344 -> 999,424 | 45 -> 48 | .528 / .549 / .531 | .579 / .576 / .538 |
| Cache, 64 KiB | 1,753,088 -> 1,638,400 | 33 -> 33 | .698 / .791 / .669 | .726 / .818 / .674 |
| Cache, whole | 4,751,360 -> 4,882,432 | 5–7 -> 4–7 | 4.204 / .895 / 4.536 | 3.645 / 1.079 / 4.135 |

The low-cache sparse transfer advantage is real on these holdouts, but
the cached whole-read tail defeats default selection. Do not use this
loopback timing as WAN p95. The next checks separate prefetch geometry
from cache/replay work and test a 32 KiB control.
