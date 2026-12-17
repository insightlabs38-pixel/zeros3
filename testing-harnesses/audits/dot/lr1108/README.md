# LR1108: a strict cache budget can increase verified rereads

[RocksDB Unified Memory Tracking (2025)](https://rocksdb.org/blog/2025/09/24/unified-memory-tracking.html)
moves several types of metadata toward a common budget and gives
separate accounting to different roles. Its
[block-cache contract](https://github.com/meta/rocksdb/wiki/Block-Cache)
also distinguishes admitted cache capacity from blocks still held by
callers. For ZeroS3, charge the wire and owned locator together, but do
not describe that as a process heap cap.

[RASK (FAST '26)](https://www.usenix.org/conference/fast26/presentation/zhao)
reduces elastic block index cardinality by exploiting spatial adjacency
and specializes a mutable range index. ZeroS3's already immutable
verified sidecar needs per-record proof lookup and has no equivalent
merge guarantee. The transferable idea is to remove redundant decoded
metadata, not to import a mutable tree or claim the paper's gains here.

model.js uses measured MA4548 costs (135,184 wire + 30,720 decoded bytes)
and a computed 6,144-byte native word locator. Its synthetic 225-key
three-pass cycle has 450 hits with wire-only charge, zero when full
entry cost is charged unchanged, and 450 when compacted. At 242 keys
the variable-width locator can still thrash; the fixed-width locator
preserves all 484 reuse hits. A hot107 plus unique scan model likewise
loses all 993 reuse hits if accounting is fixed alone. These are exact
LRU model values, not measured traffic or expected deployment hit rates.
The native holdout should replay the 225-key and near-cliff controls.
