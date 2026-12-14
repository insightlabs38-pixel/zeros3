# MA2961 · Multi-group write scratch cuts cumulative allocation

Reuse one call-local capacity-bounded buffer/entry array across
groups. agWrite consumes its buffer synchronously and the index
copies each location; no alias is retained. A single-group control
had unchanged allocation. Native ext4, five interleaved pairs per
writer, same reports, 27 syncs in the wide lane, identical final
group files and 192 exact signed ranges.

| 4,096 many-piece row mode | Allocation | CPU / wall | Sampled heap delta |
|---|---:|---:|---:|
| Current retained frames | 0.513× (5/5) | 0.615× / 0.707× (4/5 both) | 15.66 → 16.17 MB |
| Direct bounded prototype | 0.472× (5/5) | 0.763× / 0.887× (5/5, 4/5) | 1.55 → 2.07 MB |

The modest live-heap increase is the reusable scratch itself, not a
peak-RSS claim. Timing is fixture-specific. Keep the direct bounded
writer experimental. MA2963 qualifies only scratch reuse in the
existing retained regroup, not on ordinary append. Reproduce with
`bash ma2961/run.sh`.
