# LR123: actual packed read reservations reduce memory but can starve useful overlap
The existing scheduler tests the old in-flight logical count before appending another run, so its 8 MiB mark is a soft admission threshold. Actual completed-but-unconsumed backing bytes can include both encoded size-class buffers and decoded arenas. Test four alternatives to current scheduling without changing any record, chunk, range, or checksum:
1. Require exact logical fit before appending an additional task.
2. Reserve encoded and decoded capacity classes instead; allow one oversized task for progress.
3. Additionally split an eligible contiguous run to fill remaining predicted headroom.
4. Preserve the existing logical precheck and add a separate 12 MiB transient backing reservation.

| Whole active ext4 P4 workload | Current held MB / proof ms | Exact backing | Backing + prefix split | Dual guard |
|---|---:|---:|---:|---:|
| Moderate compression | 15.73 / 30.51 | 6.29 / 41.56 | 8.39 / 37.00 | 12.58 / 31.87 |
| Real release-derived mix | 11.80 / 33.31 | 6.55 / 59.34 | 7.21 / 36.53 | 6.55 / 38.89 |

Eight rotated samples per cell. Backing means actual allocated capacities in the first all-completed window before consumer output, not RSS, device reads, or an observed global peak. The reservation and held bytes differ when ownership can be shed before consumption. Prefix splitting adds run reads: the observed mixed case increased 15 → 35 ReadAt calls. Shaped slow output did not rescue strict scheduling; the same mixed case took 42.88 ms current, 73.73 exact, 46.62 prefix split, and 49.93 dual. The actual requested 100 μs sleeps are a scheduling perturbation, not measured network delay. The code allows one qualifying oversized first task to make progress and does not promise a blanket hard process-memory bound.

**Verdict:** preserve the measured tradeoff and prototype, not a new default. Accurate backing accounting is useful for diagnosing budget pressure, but tight admission can serialize work the existing scheduler overlaps. Dual accounting was gentler, yet still penalized a real mixed local read even when its final held bytes were below 12 MiB. Retain the MA186 mixed ownership fix and investigate ways to remove repeated work before changing admission.
