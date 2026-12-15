# MA3826: independently price CAR cold table allocations
Price bounded initial reservation of the parsed reference arrays and then
pre-sizing the read-side metadata assembly independently. Counts are
only hints: retain the original format/limits/read/error paths.
Array reservation is at most 4,096 entries per array and must fit
minimum encoded geometry; assembly reserves only if all field lengths
are nonnegative and total no more than 512 KiB. Above these ceilings
fallback allocation growth remains. Compare valid small and large
synthetic CAR, and the pinned external wrapped v2. Cold parsed geometry
and exact replay are independent of the optional earlier sparse index.
