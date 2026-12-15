# MA3698: qualified large STORED ZIP copy removal

Clean DF106/107 patch writes only large single STORED
batches directly and avoids a redundant read-ahead copy
for STORED spans of at least 16 MiB. It still completes the
same checked ReadAt before emitting that entry. It does not
alter DEFLATE worker state, the small-range prefetch rule,
stored bytes or the representation format.

Each runtime lane matched whole and clipped native archives,
including the 24.67 MB stored entry, and verified no output
from a simulated short underlying read. Ten signed reads
per lane on a separate optimized ZIP fixture verified the
authority body path via whole/range/fallback counters.
Five ordinary groups, four race groups, producer identity,
Linux amd64 and arm64, and exact patch/undo passed.
MA3672 separately measured the allocation and elapsed wins.
