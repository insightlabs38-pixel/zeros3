# MA1081: qualify the standalone fixed-record group transfer

Clean [patch](bulk-fixed-cursor.patch) against integrated DF65/66. Copies only complete fixed-width nonboolean values within a loaded group. Performs checked first-item decode and normal group/node transitions. Boolean, variable-width, small and giant rows retain stock paths. No preallocation, cache, codec or wire change.

- Cursor matrix: nine widths × six valid group sizes × nine mixed batch spans. Values, item number, node, group and byte cursor positions matched scalar checked traversal.
- Four actual Parquet files (Arrow LZ4_RAW, wide Snappy, another row-group profile, upstream Apache V2+Snappy control) archived and reclaimed normally. All signed whole and 4 KiB range checks matched after reopen, with deep verification. These signed receipts are correctness evidence, not HTTP timing.
- Both tests passed normally and under the race detector. Standalone AMD64 and ARM64 Linux builds passed.
- [MA1078](../MA1078/RESULT.md) supplies isolated timing: wide plain whole replay improved 10–15% in all three pairs, LZ4 improved in two and was flat in one; short-range results are mixed. Do not extrapolate to every codec or serving path.
