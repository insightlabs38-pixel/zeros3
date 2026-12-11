# MA1604: multipart workspace raw-packed and mixed-source holdouts

DF73/74 with MA1603 test-only scratch. Build 12 MiB objects using
already-compressed Git and FFmpeg release bytes. One layout is
entirely raw packed; the other has two warm packed parts and
one loose. Five interleaved pairs, 20 exact assembly hashes and
signed boundary reads. All 190 source chunk reads are retained.

| Layout | Scratch reads in candidate | Median allocated bytes |
|---|---|---:|
| Raw packed | 190 packed, 0 loose | 13,364,304 -> 1,033,048 |
| Mixed | 156 packed, 34 loose | 13,389,712 -> 1,261,944 |

Reductions repeat in all five pairs, about 92% and 91% respectively.
CPU and wall were mixed; do not claim a speedup on these lanes.
Proceed with a private workspace limited to the multipart reader
and explicit lifetime. General CAS callers keep independent
buffers; no codec, checks or read policy change.
