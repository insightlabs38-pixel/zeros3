# MA1986 — adaptive verifier buffer

Ext4 valid images, six paired rotations. Exact callback paths and
SHA-256 checked for every file. Buffer grows by powers of two and is
capped at 32 KiB. A one-byte buffer covers the all-empty lane.

| Lane | Stock cumulative allocations | Adaptive |
| --- | ---: | ---: |
| 384 small files | 1,401,632 B | 521,224 B |
| Five dense files | 236,480 B | 105,616 B |
| 64 empty files | 136,880 B | 136,624 B |

CPU medians small 2.23→2.20 ms, dense 3.25→3.34 ms, empty
0.236→0.252 ms. No CPU conclusion. The qualified MA1988 version
also slices the retained capacity to the exact old per-file length.
