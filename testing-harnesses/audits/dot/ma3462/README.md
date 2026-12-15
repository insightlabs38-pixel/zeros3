# MA3462: sealed portable owner redo bundle
DF104/105 `b82b981af56f90bbc8201e3eb055948b738b2ffa`.
Combines contiguous owner reads, bounded diagnostic copy and
checked large redo-buffer reservation. Uses the ordinary streaming
file copy, not the optional sparse extent case. Alternative to
MA3433/MA3443/MA3457; do not stack or add their isolated numbers.

Ten ordinary/nine runtime race groups passed, including every
initial diagnostic/first-error/signed oracle, a process cut
right before rewriting the old journal, and all 11 actual
import process cuts in both lanes. Both Linux artifact hashes
and exact forward/inverse passed. Recovered and diagnostic bytes
remain exact; no format or power-loss claim.
