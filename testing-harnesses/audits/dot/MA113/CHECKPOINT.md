# MA113 preliminary exactness and profiling

- Five representative native CLR assemblies: 160 normal/reused/fault/size-change getter scenarios with 17,952 callback invocations, plus 75 layout-stream shape checks. Ordered layout, typed stable sort and validated replay values match baseline receipts and accepted result digests.
- Ordered-group selector also matches the original stable sorter on 12,000 shape/pivot/tie controls. Documented ephemeral getter support retained in all current candidates.
- Actual Newtonsoft decode profile identified layout append growth: ~32.6 MB sampled allocations across 24 timed decode iterations plus preparation. Add an independent exactly-counted capacity variant rather than assuming sorting is the main cost. Preserve ownership of output vs scratch streams.
- No final preference until the priced matrix and full ordered native wire qualification.

All separately built alternatives now match the differential proof. Five-process resident decode Newton context: base 23,694,208, exact reserve alone 22,576,024, full 22,488,096 B. New System.Text.Json: 24,004,275 to 22,894,283 B (exact reserve) and 22,807,448 B (full). Generic typed ordering, stream consolidation, and validated layout value replay are preserved as independent controls, not assumed cumulative CPU improvements. Native range timing overlaps. The remainder of qualification compares reserve plus stable section ordering without the two smaller changes.
