# MA4060: clean small-file DEX parser window

Cap the first window allocation at the known file length or the
existing 1 MiB maximum, whichever is smaller. Keep exactly the
same ReaderAt offsets and lengths, clipping, reuse and EOF logic.
Require two actual DEX managed bodies, tiny and >1 MiB reader
geometry, existing whole managed lifecycle, ordinary/race, both
Linux builds and exact patch inversion. Independent of CLR
identity indexes and of temporary run changes.
