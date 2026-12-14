# MA3170 · Checked signed bundle range trace

All 72 signed member reads matched the original pack bodies; the full
scrub passed and reopening returned every uploaded object. The
[trace](raw/ranges.txt) records only offset/length and a numeric label
for each of seven origin objects. No URLs, credentials or payload bytes.

Feeding this controlled actual layout into [LR867](../lr867/README.md)
did not change its decision. Among 27 parameter sets at stable delay,
the richer planner matched the better estimated plain/greedy baseline
in every independent-pipe case; it was effectively tied by median in
the shared-rate case, with one loss over 1% and two wins over 1%.
With rising delay it was up to 13% worse in the modeled independent
lane. Sparse always used the same requests in both models. These are
models on actual offsets, not additional measured network timings.
