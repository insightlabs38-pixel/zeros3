# MA3656: typed pruning frame validation on the current owner

Replays the DF103 MA3322/MA3343 typed entry point over MA3626
frame scratch with conservative ordinary fallback. Exact
frame bytes, parsed rows and errors (including legacy UTF-8)
matched both parser controls in normal and race.

At 65,536 current canonical IDs, the one-key case used
6.90 MB instead of 19.95–19.97 MB (12.5 vs 23.7–25.3 ms);
the many-key case used 7.00 MB instead of 20.29–22.65 MB
(16.2 vs 31.1–33.1 ms). Both beat both stock arms in all five
trials. At 240,000, wide 74–75 MB dropped to 24 MB with the
same rows. Legacy malformed UTF-8 deliberately falls back
and at 65,536 lost on every timing pair. These are direct
frame pricing receipts, not an apply/replay improvement.
