# LR843 · Exact residual-reach cutoff

After k comparisons of n, future prefixes cannot score more than
current score + n−k. The incumbent changes only for a strictly higher
score. If the bound is at or below the incumbent, no later prefix can
replace it. This bound falls by two only after a mismatch, so check it
on that branch. The original earliest-best tie behavior stays intact.

All 131,071 binary match patterns through length 16 agree. A 65,536-byte
all-different control reads 32,768 positions instead of 65,536;
alternating and delayed winners still scan fully. Exhaustive toy
comparisons fell 14.7%; these are comparison counts, not profiler results.
MA3056 checks native forward/backward, tail mismatches and framed
output before deciding whether it is worthwhile in actual codec work.

Run `node lr843/reach.js`.
