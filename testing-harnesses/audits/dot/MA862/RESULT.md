# MA862: hold SST parse/prefix changes on the narrow native corpus
Four accepted Pebble/RocksDB layouts, 3–75 blocks, **1,792 exact routed SST range reads** in four rotated modes. Both the single typed parse and combined first offset/record prefix walk preserved actual reconstructed bytes, representation digest and route. No physical packed-record reader changes.

- Single parse: two three-block Zstd files near allocation parity; RocksDB LZ4 about 9% fewer allocated bytes; LZ4HC CPU ratio 1.136 even though wall stayed near parity.
- Prefix walk alone saves a small vector, negligible bytes here; CPU had no consistent gain and an LZ4HC timing set was worse. Neither is ready to qualify from these narrow fixtures; broad metadata should be tested separately before rejecting the mechanism.
- A fifth, Pebble format 7 pack, was rejected by the current native reader at construction (unknown footer layout) and produced **no timing**. The original whole matrix records that nonzero run with the four accepted subcases kept intact. Do not alter format or limits to gain a fifth sample.
[Raw exact matrix](raw/matrix.log), [paired summary](raw/summary.txt).
