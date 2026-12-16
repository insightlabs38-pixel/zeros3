# LR1070: explicit Bloom and real ordering differential
[DuckDB's pinned-major writer options](https://duckdb.org/docs/2.0/sql/statements/copy)
expose Bloom and dictionary limits; the [SpurDB benchmark](https://github.com/onehouseinc/spurdb/blob/86e194132a2e473a09ed666f7546b9424641d6ae/docs/benchmarks.md)
motivates random trace-ID lookups. Controlled 8,192-entry dictionary
limit, real per-column Bloom metadata and four exact layout/filter
variants. 56 independent logical equality checks for actual reads.
- Day-zero 89-span arrival: no-Bloom 1,538,753 bytes / 11 reads; Bloom
  1,545,521 / 18. Clustering with no Bloom reads 332,673 / 5, with Bloom
  332,817 / 6. The arrival 28-span case reads modestly fewer bytes
  with Bloom, but makes more file-interface calls.
- Explicit Bloom added 217,868 B to both-day arrival files with this
  permissive dictionary limit. Only 13,536 B were trace-ID filters; do
  not attribute all bytes to that column.
- The all-zero absent ID was outside arrival min/max ranges; both
  filter arms naturally skip it. It is not a measurement of Bloom's
  negative value. LR1074 stages independent interior misses and a
  narrower same-pair dictionary guard. No latency or deployed claim.
