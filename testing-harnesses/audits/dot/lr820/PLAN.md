# LR820 · Repeated write history as a survivor lifetime signal

[MINOS §4.1](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-guo.pdf)
separates user write timing from GC relocations. LR819's last-gap
test barely activated; exact future invalidation separated geometry
well. Test one stronger but still inexpensive online signal:
EWMA of gaps between real updates, at least two observed updates,
and recent activity. Never refresh the signal during compaction.
ZeroS3's current per-digest generations and separate families make
this a probe, not a database-wide heat-map recommendation.

Use two new seeds per spread/stable/rotating workload, unchanged
split feasibility (at least 256 KiB per class) and priced sealing of
both boundaries. Use future labels only after the predictor has
chosen, to count false short/long bytes. Compare independently to
the matched spotless-only baseline and fail if any replayed live
digest or generation changes. No copy ordering or policy changes
in native code.
