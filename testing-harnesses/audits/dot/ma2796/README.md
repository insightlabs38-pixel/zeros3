# MA2796: 16 KiB is a better experimental opt-in window size

Same native diagnostic binary, window coalescing disabled. Compare
4, 16, 64 and 128 KiB alignment at 0/32 MiB shared body-cache
budgets. Six rotated timing pairs per comparison, three successive
request phases. All 29,376 timed signed responses were exact.
Separate physical counters taken in three runs, not in timing.

| Native fixture | 128 KiB window median bytes/pass, cache off | 16 KiB bytes/pass |
|---|---:|---:|
| Tiny | 21.76–22.94 MB | 3.56–3.67 MB |
| Wide | 22.96–23.22 MB | 12.83 MB |

16 KiB adds some read calls: tiny ~166–175→217–224, wide
175–177→195, while moving fewer bytes. Tiny paired CPU
0.757–0.867× and wall 0.808–0.898× across six conditions.
Wide timing mixed, but uncached allocation was 17–18% lower.
4 KiB uses fewer bytes on tiny, but more calls and worse timing
in some wide lanes. This favors 16 KiB as an experimental choice,
not enabling windows by default. Confirm against the exact owner,
natural versioned history, and the ordinary window-off control.
