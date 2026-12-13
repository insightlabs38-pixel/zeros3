# LR809: actually exercise graded compression staging

The author-paper motivation and frozen corpus are in LR808. Correct
the test to use 18 MiB outputs and pass the intermediate fan-out to
the actual preparation worker pool. Each pass used eight parallel
stage windows. All six light-traffic candidate passes exercised
two workers in all eight windows; bursts retained one worker and
quiet retained full fan-out. All 36 output identity/size receipts
matched and every signed and reopened byte was exact.

Light-load median wall ratio was 0.676×, but only four of six pairs
met the 8% win threshold (five required). Median CPU was 1.024×.
The data contain large outliers, including in the quiet arm where
both labels use the same preparation width. The burst median
matched-arrival p95 ratio was 1.008× with two very large outliers.
No default selected. The coverage correction lets a future run
test the right stage; it does not establish a stable workload win.

The contiguous gzip pieces reconstruct the complete paired receipt
with `zcat raw/paired.log.[0-9][0-9].gz`.
