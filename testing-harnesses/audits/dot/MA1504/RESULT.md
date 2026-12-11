# MA1504: paired raw co-read timings with process CPU

Interleave seven stock/candidate pairs with alternating order on the same native raw files as MA1502. Warm the input file and collect garbage before each measured invocation. Every emitted sidecar and independent full proof matched on all 42 measurements. Wall and process CPU were measured separately; file-layer bytes and calls repeated exactly.

| Shape | Stock → co-read median elapsed | Stock → co-read median CPU | Faster pairs, CPU |
|---|---:|---:|---:|
| Large records | 42.04→37.87 ms | 42.45→38.06 ms | 7/7 |
| Mixed sizes | 8.54→8.07 ms | 8.54→8.11 ms | 5/7 |
| Tiny no-index control | 3.01→3.00 ms | 3.02→3.00 ms | 4/7 |

This resolves the grouped large-lane outliers in a second bracket, but it is not an independent corpus. Large records kept the exact 38.05→19.04 MB and 744→164 file-layer reductions. The tiny control still does about five times as many reads to return no index: never select co-reading for that lane. Continue with modest all-raw disposable pack fixtures containing actual release archives and a guard on indexed bytes, then consider a patch. No default or change to checks.

Reproduce by adding this measurement and the MA1502 helper to DF71/72 and running the test in the receipt.
