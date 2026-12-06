# LR94: policy thresholds do not transfer; cheaper candidate generation is viable

New pinned Loghub data (Spark, BGL, Zookeeper, Thunderbird) confirmed
the current six-record rerank as non-default: +3,049 bytes across
four fresh batches, despite savings in the older fixtures. A staged
3→6 rule avoided loss there but never improved either confirmation
cohort. Margin guards and 9 records did not produce a robust saving
per trial. Across 2,240 randomized six-record stress draws, 368
regressed at no margin and 173 still regressed with a 2 KiB margin.
Rigorous observed-only bounds certified no winner in any of the
13,440 draws across all widths and margins. These are static workload
stress frequencies, not predictions for an arbitrary store.

In warm local raw/Deflate source packs, verified six-record reads
took median 0.25–0.64 ms vs 53–111 ms for scoring. Fresh compressed
lanes were 0.48/57.12 ms. No network or cold-disk cost is implied.

A separate one-stage, size-only candidate set avoids the old
first-block scorer. Three full records delivered actual, verified:

| Cohort | Paired selector elapsed | Allocated | Bytes saved |
|---|---:|---:|---:|
| Original | 0.720× | 1.298× | 14,707 |
| Additional | 0.817× | 1.301× | 2,373 |
| Fresh sources | 0.740× | 1.304× | 340 |

It did 3–4% more verified source reads, allocated ~30% more, and two
individual packs grew. Nine records did not pay. Preserve the
three-record preview, without altering the preferred audit chain.
