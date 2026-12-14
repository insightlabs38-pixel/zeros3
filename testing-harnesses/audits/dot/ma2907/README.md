# MA2907 · Typed scan scratch helps full native reclaim

Against the already-qualified MA2899 raw-buffer scratch, bounded
typed entry reuse cut full native compaction allocations from
34.41 MB to 27.41 MB (20.3%, all seven pairs). Median paired CPU and
wall were 9.5% and 8.1% lower (5/7), with one unusually slow stock
trial; allocation is the stronger result. Excluding that pair, median CPU
and wall ratios were 0.949× and 0.957×. [MA2901](../ma2901/README.md)
measured a much larger effect in the isolated scan, not whole reclaim.

Three ext4 groups, 24,000 seed pins, 90% retirement. Exact group
tree, 4,710,511 reported reclaimed bytes, 230,400 copied bytes,
96 exact signed ranges and deep verify. The only variant reused
typed scan rows across bounded victims, keeping owned survivor
frames, full CRC parsing, kinds and order. [MA2911](../ma2911/PLAN.md)
qualifies a one-scanner standalone patch. Replay `bash ma2907/run.sh`.
