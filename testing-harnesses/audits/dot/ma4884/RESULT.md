# MA4884: guarded envelope under multiplexed load

Independent mixed current and retained versions, missing items, escaped
metadata, 1 or 4 signed TLS HTTP/2 clients. Changed inputs, active guard
and adoption counters, closes and follow-up responses were exact in both
lanes. Two explicitly sized buffered duplicate controls. The small
response always remains on the buffered implementation.

| Lane | Reply bytes | Clients | Arm | Allocated MB | Process CPU ms | Wall ms | Wins (alloc/CPU/wall) |
|---|---:|---:|---|---:|---:|---:|---|
| focus | 4,970 | 1 | buffered | 0.068 | 0.951 | 0.846 | controls |
| focus | 4,970 | 1 | envelope | 0.070 | 0.865 | 0.976 | 1/3 / 1/3 / 1/3 |
| focus | 4,970 | 1 | envelope + adoption | 0.066 | 0.698 | 0.779 | 2/3 / 2/3 / 2/3 |
| focus | 4,970 | 4 | buffered | 0.256 | 1.105 | 0.691 | controls |
| focus | 4,970 | 4 | envelope | 0.257 | 1.012 | 0.747 | 1/3 / 1/3 / 0/3 |
| focus | 4,970 | 4 | envelope + adoption | 0.255 | 1.221 | 0.718 | 2/3 / 1/3 / 0/3 |
| focus | 968,609 | 1 | buffered | 10.375 | 20.634 | 14.800 | controls |
| focus | 968,609 | 1 | envelope | 8.501 | 8.248 | 6.331 | 2/3 / 3/3 / 3/3 |
| focus | 968,609 | 1 | envelope + adoption | 7.444 | 8.535 | 5.948 | 2/3 / 3/3 / 3/3 |
| focus | 968,609 | 4 | buffered | 37.410 | 71.302 | 36.642 | controls |
| focus | 968,609 | 4 | envelope | 25.052 | 49.366 | 26.942 | 3/3 / 3/3 / 2/3 |
| focus | 968,609 | 4 | envelope + adoption | 27.836 | 37.387 | 19.389 | 3/3 / 2/3 / 2/3 |
| race | 4,970 | 1 | buffered | 0.110 | 1.897 | 1.652 | controls |
| race | 4,970 | 1 | envelope | 0.122 | 1.828 | 1.654 | 0/3 / 1/3 / 0/3 |
| race | 4,970 | 1 | envelope + adoption | 0.106 | 1.831 | 1.605 | 2/3 / 2/3 / 2/3 |
| race | 4,970 | 4 | buffered | 0.383 | 7.964 | 4.218 | controls |
| race | 4,970 | 4 | envelope | 0.380 | 15.429 | 8.526 | 0/3 / 1/3 / 1/3 |
| race | 4,970 | 4 | envelope + adoption | 0.358 | 10.970 | 6.602 | 0/3 / 1/3 / 0/3 |
| race | 968,609 | 1 | buffered | 14.226 | 147.139 | 127.417 | controls |
| race | 968,609 | 1 | envelope | 10.275 | 100.449 | 81.756 | 3/3 / 3/3 / 3/3 |
| race | 968,609 | 1 | envelope + adoption | 9.250 | 84.203 | 70.776 | 3/3 / 3/3 / 3/3 |
| race | 968,609 | 4 | buffered | 50.634 | 960.413 | 486.305 | controls |
| race | 968,609 | 4 | envelope | 37.717 | 650.896 | 329.332 | 3/3 / 3/3 / 3/3 |
| race | 968,609 | 4 | envelope + adoption | 33.670 | 643.542 | 326.327 | 3/3 / 2/3 / 2/3 |

Comparable local process measurements only; retain the early-close and
exact wire guard in any clean patch. Neither default nor upstream merge.

Select envelope-only for the clean carry. In the four-client wide case,
wall gains beat both stocks in 2/3 ordinary and 3/3 race rounds. Adding
inner adoption did not dominate: its ordinary allocation median increased
and the race elapsed gains were not consistently better. Keep the typed
inner copying semantics and preserve small-batch framing.
