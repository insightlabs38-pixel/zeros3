# MA2771: sealed allocation savings during group reload

For owner engine `fdb3c553890488ad1c9da2f38c94a96513e60944`.
Exact zero-fuzz reapply yields
`b01a000d0911dcd142152e1a1cfb55edba6df9e5`. This patch is
independent of the MA2770 overlay. No new format, persistent
scratch storage, or producer-closure change.

Only a grouped index reload uses the combined bounded seal
read buffer (512 KiB maximum) and entry capacity hint (8,192
maximum). Single-group reads and ordinary verification keep
their stock allocation path. CRC, parsing and fallback checks
are unchanged. MA2769's stock/placebo trial found 21–28% less
allocation across all 36 matched stock/combined pairs, with
larger-group CPU improving and tiny elapsed not distinguishable
from placebo.

The clean patch exactly reproduced all three native digests,
including the 56,000-frame default group target. Ten focused
race cases, 288 exact signed responses from an independent
reader, and Linux amd64/arm64 builds passed.
