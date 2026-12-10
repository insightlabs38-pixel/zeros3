# MA858: a single verified Parquet parse wins on wide native ranges
Fresh wide valid files generated using a [pinned PyArrow release](https://pypi.org/project/pyarrow/21.0.0/#files); 96 row groups, 18 columns, 3,458 parsed segments in the accepted wide files. Compare adapter parse-once only against stock on the same verified short-stream DF63 basis, eleven interleaved pairs. All **1,408 routed measured reads** across these four accepted fixtures returned exact bytes and retained the same representation identity.

| Fixture | Paired CPU | Wall | Allocated bytes | CPU wins |
|---|---:|---:|---:|---:|
| Original row-group control | .882 | .885 | .895 | 10/11 |
| Original narrow Zstd control | .984 | 1.003 | .989 | 6/11 |
| Wide Snappy | .571 | .565 | .605 | 10/11 |
| Wide uncompressed | .573 | .566 | .573 | 11/11 |

The smaller initial slowdowns from [MA857](../MA857/RESULT.md) did not reproduce. The wide Zstd fixture was rejected before timing by the existing synchronous frame budget. The original matrix retains that failed subcase and all 88 valid rows; a separate focused run explicitly asserts the expected limit without rerunning successful lanes. No budget, codec, member format, stat/proof or cross-request cache changed. Qualify the smallest adapter reuse separately.
[Exact fixtures](raw/fixtures.txt), [paired results](raw/summary.txt), [untouched matrix](raw/matrix.log), [Zstd limit control](raw/zstd-control.log).
