# LR328: merging gaps still loses to whole-object fetch for the median

Repeated exact native page tapes on 130 changed curl roots, three page widths, two captures. Packed the compressed pieces contiguously in a model and merged any gap cheaper than another serial round trip. Index fetches and per-slice auth overhead excluded, favoring slicing under these otherwise equal assumptions.

At the friendliest tested link (0.1 ms / 1 Gbit), the best median (16 KiB pages) is 1.153 ms vs 1.025 ms for fetching the whole original encoded component. Only 45/130 reads individually improve. At 80 ms / 100 Mbit, merging collapses almost every root to one larger interval, a modeled 91.883 ms vs 89.245 ms, and only 10/130 improve. 1 or 4 KiB slices were worse at each median. Full raw table includes all rate points; parallel HTTP/connection effects were not measured. No reason yet to implement selective remote slicing as a default.
