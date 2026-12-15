# MA3830: avoid the oversized prefix, hold speculative tail

Normal and race: exact native origin bytes for all 18 lanes each,
including close/drain and hard page accounting. Skipping the oversized
range instead of clipping it preserves the 16 KiB head-only control
and the ordinary wide 2 MiB demand. Correct late predictions move
work earlier without lowering total bytes or GETs (48 KiB / 2 GETs).

A wrong prediction costs 64 KiB and 3 GETs unrestricted, or 32 KiB
and 2 GETs with the two-page suffix bound, versus stock 16 KiB and
1 GET. The capped variant avoids the clipped-prefix disaster from
MA3802 but still doubles fetch on this false prediction.
No latency recommendation: this fixture deliberately settles early
work before demand. [LR944](../lr944/README.md) models how overlap
can reverse with origin concurrency and sets the next measurement
conditions. Hold both as policy defaults.
