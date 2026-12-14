# MA3088 · Qualified four shards at the explicit 1 MiB cache size

Stand-alone `sealed-df94-explicit-tiny-namespace-cache.patch`
targets DF94-close `2cb714ae5c9124f409be5d433bbe2ff805f057f5`.
Candidate Git blob `3cbf8ebaa71c031a66a44de1cdaffecdb443ea52`. Do not stack stamped patches.

Only an explicit 1 MiB namespace page cache uses four shards with
four adjacent pages permuted across them. Total cache byte charge,
LRU, page validation, and every other setting (including the
32 MiB default) stay unchanged. No persisted format changes.

All 7 normal and 7 race groups, both Linux builds, and exact
patch reapply passed. Each lane compared 512 concurrent signed HEAD
observations and kept warmed checked page reads at zero in the
candidate (stock read 62 normally and 98 under race in this fixture).
The separate MA3082 trial has the wider 78,000 signed observations.
Do not generalize to other sizes or claim a universal tail speedup.
