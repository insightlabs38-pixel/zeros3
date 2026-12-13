# MA2802: keep accelerated CRC and reuse copied row scratch

On the pinned Go toolchain, slicing private row scratch into
the accelerated library CRC makes the array escape (MA2799).
Test standard checksum with a fresh copy, software byte table,
slicing-by-eight, and standard checksum with private pooled scratch.
All 610,304 validated on-disk rows matched their original CRC-32C;
both cohorts also passed 60,000 generated valid rows each.

| Layout | Reusable-scratch paired wall ratio, linear / strided |
|---|---:|
| Archive | 0.634 / 0.684 |
| Large | 0.965 / 0.831 |

On 4,096 reads, stock allocated 4,096 times and the warmed pool
allocated zero. Timed 65,536-row passes used about 4.19 MB stock
and ~328 B median in steady pool operation. Large linear timing
won only four of eight pairs; lookup work, filesystem, fault
handling and handler time are excluded from this CRC-only test.
Slicing-by-eight was mixed and the simple byte table worse.
Try preserving the standard accelerated checksum in the native
mapped path rather than adding a new CRC. No format or check change.
