# Structured read follow-through, DF65/66

The code below is a **staging checkpoint, not seven accepted patches**. Qualify only against actual phase names and receipts. Base is the frozen [DF65/66 integration](https://github.com/insightlabs38-pixel/zeros3/commit/097a411a83bf7e7a323ddc16d3c9f05e929b0b40). Use the already qualified [Parquet stack](MA1106/RESULT.md) and [SST patch](MA1112/RESULT.md) independently unless a downstream composition is explicitly evaluated.
 
|Stage|Next verification|
|---|---|
|MA1116|Clean projected Parquet add-on; exact explicit-layout and signed fixtures; preserve MA1115 timing caveat.|
|MA1117|Large Parquet wrapper charge; both wrapper and projected row residency under the same 2 MiB cap.|
|MA1118|Six original Parquet/SST fixtures; no memo, each separately, both, SST wrapper charge alone, both plus SST wrapper correction; 3/4/8 MiB, per-class exact bytes.|
|MA1119|Avoid rebuilding a joined Parquet recipe for validated serving: raw head + authenticated member table, unchanged portable wire parser. Cold paired measurements plus signed parity at 2 MiB.|
|MA1120|Compact SST plus sparse prefix, static charge without reflective scans. Recover independent patch only after producer/physical/race checks.|
|MA1121|Inline one terminal hard Parquet page with the same global replay-token gate. Include real Brotli V1/V2, LZ4, straddles, whole-file and concurrent signed checks.|
|MA1122|Initialize only the provably touched column on a single-page range. Real 512/768-column Arrow fixtures, 12-column and boundary controls.|
 
For resumption, compare phase log/test names and input hashes rather than trusting an existing exit file. Early MA1116/1117 launch scripts selected only strict producer identity; the updated scripts require their exact higher-level test names in both logs. One lock serializes native phases. Data seeds, frozen engine, and prior base patches are not modified. No production branch changes.
