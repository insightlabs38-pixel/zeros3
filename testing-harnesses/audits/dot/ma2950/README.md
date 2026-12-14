# MA2950 · Qualified compact completed authority nodes

Keep one size/depth record per successfully checked digest rather
than three maps and a freshly allocated summary authRecord.
Only pending and faulted nodes retain full cached records.
All subsequent alias, base-size and depth checks use the exact
verified values. The original map-based cycle path is unchanged.

This standalone one-stamp package builds on MA2938's fenced roster.
Both normal and race prove 120 signed reads, including aliased
authority roots, exact live/orphan rosters, delta and base
retention, incremental-vs-full graph parity, legacy and producer
controls. Both Linux architectures build.

[MA2939](../ma2939/README.md) and [MA2944](../ma2944/README.md)
are the separate paired measurements. This clean release's native
runs are qualification, not another A/B timing comparison. Do not
add or extrapolate the stage ratios. Replay: `bash ma2950/run.sh`.
