# MA4882: v3 native batch capture and envelope ablation

Pinned original DF123/124 source, ext4, signed TLS HTTP/2.
Stock controls use known length to isolate copying from framing. All
arms retained the exact wire bytes, item statuses, receive order, and
near-limit accepted/refused behavior. Process metrics include the client.
Three rotating rounds per workload and lane.

| Lane | Work | Arm | Median allocation MB | Process CPU ms | Wall ms | Allocation/CPU/wall wins vs both stocks |
|---|---|---|---:|---:|---:|---|
| focus | 6,945 B | buffered | 0.108 | 0.509 | 0.424 | controls |
| focus | 6,945 B | adopt only | 0.122 | 0.504 | 0.457 | 0/3 / 0/3 / 0/3 |
| focus | 6,945 B | envelope only | 0.096 | 0.524 | 0.442 | 3/3 / 1/3 / 1/3 |
| focus | 6,945 B | both | 0.070 | 0.417 | 0.344 | 3/3 / 1/3 / 1/3 |
| focus | 1,968,824 B | buffered | 24.413 | 23.504 | 17.029 | controls |
| focus | 1,968,824 B | adopt only | 21.428 | 19.286 | 14.969 | 3/3 / 2/3 / 2/3 |
| focus | 1,968,824 B | envelope only | 13.353 | 14.099 | 9.616 | 3/3 / 3/3 / 3/3 |
| focus | 1,968,824 B | both | 11.034 | 14.455 | 9.817 | 3/3 / 3/3 / 3/3 |
| race | 6,945 B | buffered | 0.152 | 2.591 | 2.251 | controls |
| race | 6,945 B | adopt only | 0.123 | 4.391 | 3.856 | 3/3 / 1/3 / 1/3 |
| race | 6,945 B | envelope only | 0.097 | 2.043 | 1.650 | 3/3 / 2/3 / 2/3 |
| race | 6,945 B | both | 0.107 | 1.936 | 1.641 | 3/3 / 3/3 / 3/3 |
| race | 1,968,824 B | buffered | 27.577 | 253.041 | 223.882 | controls |
| race | 1,968,824 B | adopt only | 27.078 | 239.040 | 210.513 | 1/3 / 1/3 / 1/3 |
| race | 1,968,824 B | envelope only | 14.952 | 138.956 | 122.244 | 3/3 / 3/3 / 3/3 |
| race | 1,968,824 B | both | 14.938 | 138.473 | 119.898 | 3/3 / 2/3 / 2/3 |

Experimental evidence only; no unsupported default or deployment recommendation.
