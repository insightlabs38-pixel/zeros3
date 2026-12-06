# MA113 preliminary exactness and profiling

- Five representative native CLR assemblies: 160 normal/reused/fault/size-change getter scenarios with 17,952 callback invocations, plus 75 layout-stream shape checks. Ordered layout, typed stable sort and validated replay values match baseline receipts and accepted result digests.
- Ordered-group selector also matches the original stable sorter on 12,000 shape/pivot/tie controls. Documented ephemeral getter support retained in all current candidates.
- Actual Newtonsoft decode profile identified layout append growth: ~32.6 MB sampled allocations across 24 timed decode iterations plus preparation. Add an independent exactly-counted capacity variant rather than assuming sorting is the main cost. Preserve ownership of output vs scratch streams.
- No final preference until the priced matrix and full ordered native wire qualification.
