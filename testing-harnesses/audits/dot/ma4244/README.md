# MA4244: bound explicit Parquet pad allocation after validation

The already single-parse native adapter drops from 28,738 to 10,211
allocation calls on the 192-column fixture and 31,619 to 13,095 on the
768-column fixture (64.5%/58.6%). These compare the old **direct**
parser with the same direct parser plus a validated 2–4,096-element
reserve. They are not the earlier serialized/double-parse numbers.

The recipe, address and membership checks are unchanged. Zero, one,
and larger pad counts retain the original allocation route. Ordinary
and race lanes cover 990 exact width/count/budget/truncation controls
and the concurrent signed/whole/wide paths. Independent Brotli,
LZ4_RAW, and nested samples replay exactly; Gzip retains its existing
clean fallback with exact signed bytes.

This clean patch composes MA4216 from pristine once. It is not
a second producer stamp to stack on the earlier patch. Both Linux
builds and exact forward/inverse verify; no wire change.
[MA4256](../ma4256/PLAN.md) measures allocated bytes and CPU separately
before drawing performance conclusions beyond allocation calls.
