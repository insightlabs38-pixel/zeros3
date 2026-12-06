# LR111: retain rolling matches, shrink the anchor index

**The inexpensive offset-only lane was not broadly good enough.**
It was faster in isolation but lost too much of the native XD price
on shuffled source tar. A 25% independent-price acceptance gate
still added trial CPU on several large lanes: LZ4 tree 48.1 → 63.1 ms,
LZ4 tar 81.9 → 99.6 ms and jq tar 88.9 → 98.4 ms in the P2 panel.
It helped the small aligned Litestream cases, not a general choice.

Sampling the content-anchored rolling index retained the valuable
shift tolerance. Pure reuse of the exact stock table produced identical
envelopes; giving it a sparser index cut both memory and CPU.

| P2 encoder only, five rotations | Dense ms / MB / payload B | 1-in-8 and recycled |
|---|---:|---:|
| jq tar | 99.46 / 82.13 / 124,966 | 27.76 / 11.02 / 125,434 |
| jq tree | 65.25 / 60.82 / 111,861 | 21.93 / 9.63 / 112,713 |
| LZ4 tar | 67.81 / 61.73 / 168,330 | 24.02 / 10.65 / 165,814 |
| LZ4 tree | 56.12 / 44.13 / 105,260 | 21.35 / 8.07 / 106,458 |
| Held-out Litestream tar | 19.31 / 11.65 / 1,679 | 4.12 / 1.95 / 1,766 |

All eight raw tree/tar lanes retained their original exact-base
semantics. The 1-in-8 final payload change adds at most 1,198 B
among the eight and is under 3% of each complete preview archive.
A 1-in-32 floor cut more CPU but lost over 7 KB on LZ4 tree.
The separate P4 panel confirmed 1-in-4 and 1-in-16 speed/space
trade-offs. Timings exclude sketch ranking and bundle I/O.
All winning envelope variants replayed byte-exactly. No engine
change in LR111. MA174 should test native end-to-end 1-in-8 plus
serial workspace reuse against the same published preview.
