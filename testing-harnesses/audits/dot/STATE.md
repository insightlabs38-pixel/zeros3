# ZeroS3 Dot research state

- MA54 ACTIVE, owner `f3198388fbc0f28e930bffdc596ef4c8`, lease through 2026-12-05T10:37:43Z; closed DF39 pin.
- Stream-only heap emits identical bytes without a second full posting array: 256,000 postings 43.95 to 25.51 ms, 6,120,552 B/op unchanged; all three paired ratios <=0.600. The visitor composition reduced allocation but retained an adverse wide outlier, so preserve it separately.
- Selected for final qualification: exact roots, binary digest reuse, stream only above the 131,072-posting gate. Recheck native catalogs and actual compaction; final checks compare gate neighbors, exact MA53-composed patch, focused race and standalone.
