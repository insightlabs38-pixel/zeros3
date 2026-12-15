# MA3826: bounded reservation lowers cold CAR allocation

Native recipe geometry and exact complete archive hashes agreed in
four valid fixtures, normal and race. The two factors are bounded
reservation of parse arrays and bounded pre-sizing of assembled table.
No decoder checks, maximum sizes, format, or sparse-index work changed.

Median of ten cold parses per ordinary arm (seven pairs):
- Public wrapped CARv2: 8.25 MB to 5.20 MB arrays-only, 6.55 MB
  assembly-only, 3.50 MB combined. Combined time 0.693x, 7/7 wins.
- Wide generated CARv1: 77.55 to 57.31 MB combined, 7/7 time wins.
- Wide generated CARv2: 10.52 to 4.21 MB combined, 7/7 time wins.
- Small: 140.64 to 98.88 KB; the assembly guard doesn't reserve.

These are cumulative cold parsed-table allocations, not retained
cache bytes or signed-path throughput. MA3856 checks the standalone
clean combination and actual signed public holdouts.
