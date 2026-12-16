# MA4410: full bitmap clearing does not scale with inactive roster
Same ordinal, stock, and sparse-bit observer order across 8,192–262,144
entries, ordinary and race. At 262,144 table rows and five reached nodes,
2,048 rounds use 0.62 ms stock, 1.23 ms dense bitmap, 0.45 ms sparse clear
(median process CPU). At 65,536 rows and 4,096 reached nodes, dense and sparse
are near parity (~8.4/8.2 ms), vs 28.4 ms stock. With nearly the whole roster
reached, sparse clearing costs ~1 ms more than dense. No retained-memory gain
and no real prevalence claim. Keep broad-table optimization separate; restrict
the clean bitset candidate to a one-KiB maximum.
