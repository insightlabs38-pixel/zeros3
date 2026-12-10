# MA1149: hold out nonuniform trailers from real RocksDB DB flushes

Existing wide fixture SSTs were created by external SstFileWriter, which often writes uniform sequence words. Generate two independent 32,768-row tables (plain and Snappy) from actual RocksDB flushes with shuffled insertion order and a held pre-write snapshot. Keep seed, codec, Rocksdict version and SHA pins; DB session properties may change the exact bytes when regenerated, so do not pool a regenerated archive with these readings.

Require genuine native SST construction, nonconstant trailer values and a 32-bit delta lane. Compare every projected trailer value with the ordinary parser, verify exactly unchanged re-encoding and the charge of the retained projection, then perform 512 signed packed ranges and two whole reads under normal and race with no fallback. Exact boundary modes exercised separately in MA1148. This screens the replay shape, not a new format or production capacity recommendation.
