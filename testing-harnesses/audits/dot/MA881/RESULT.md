# MA881: SST framing scratch cuts allocator calls, not enough total work
144 actual DF64 native constructions across four inputs, four arms and nine paired orders. All arms retained exactly identical serialized roots, member order and source bytes. Scope is the normal restart inference traversal, not the moving range reader. The mode either keeps only previous key length, omits the unused per-entry shared-prefix slice, or does both while checking the same structural fields.

| Fixture | Keyless CPU / B | Shared-less CPU / B | Both CPU / B |
|---|---:|---:|---:|
| wide raw | .940 / .995 | .969 / .988 | .983 / .983 |
| wide Snappy | .977 / .997 | .972 / .993 | 1.028 / .990 |
| hard LZ4HC | .992 / 1.015 | .883 / .982 | .944 / .982 |
| source-derived curl | .993 / 1.000 | 1.002 / .999 | 1.021 / .998 |

Combined allocation **counts** dropped 23% on wide raw and 14% on Snappy, but bytes fell <2% and whole construction CPU was mixed. Hold these changes; the stronger MA880 checked-payload reread bypass is independently investigated, neither change is stacked. Next isolate the exact Snappy predictor-search CPU/recipe tradeoff in [MA886](../MA886/PLAN.md).
