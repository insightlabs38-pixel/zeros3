# MA2912 · Scoped idle guard does not add measurable reload allocation

Against the stock apply body in the same pinned DF91 engine,
the added per-group frame and tomb counters reconstructed all
24,000 exact locations, identical live-byte counts, and the same
2,304,000 frame bytes in the actual ext4 grouped fixture.

Allocations were effectively identical. CPU and wall paired
medians were 0.979× and 0.958×, but each won only four of seven
and one paired timing was a large outlier. No consistent warm
reload overhead or speedup is established. Correctness still
rests on MA2908's full normal, race and cross-process checks.
Reproduce with `bash ma2912/run.sh`.
