# LR902: Real installer images separate the Gear opportunity

Full [OpenBSD 8.0 installation images](https://www.openbsd.org/80.html),
publisher SHA-256 matched for amd64, i386 and arm64. These were
read as ordinary bytes, not mounted or booted. Hardware running
the scanner was x86-64; image labels are not benchmark hosts.

All three full files had identical cut digests under every LR900/901
scanner and four arrival widths, ordinary and race. The arm64
file has 19.60 MB of its 45.09 MB in equal-byte runs at least
256 KiB; amd64 and i386 have none that long.

| Original image | Full-input stock / prefix / stock, ms (three-run medians) |
|---|---:|
| amd64 | 2.00 / 1.84 / 1.94 |
| i386 | 1.45 / 1.47 / 1.58 |
| arm64 | 18.09 / 10.82 / 18.81 |

On the arm64 bytes, prefix gating beat the duplicate-stock pair
in all three bulk rounds. Fragmented stock sometimes varied far
more than the candidate (one 171 ms run), so do not generalize
those timing ratios. This is authentic positive evidence for a
padded image, not proof of native PUT gain or ordinary-file
benefit. No CDC boundary, default or storage format change.

[Inputs and publisher hashes](inputs.json) · [Run geometry](raw/verified-geometry.jsonl) ·
[Normal](receipts/focus.log) · [Race](receipts/race.log) · [Timing](receipts/bench.log)
