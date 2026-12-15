# MA3946: path-corpus holdout for metadata scratch vs prefix
Use the actual pinned native Go installation's regular source paths
as an unmodified control; log SHA-256 of each exact key stream. Test
two derived distributions: one in seven near-1KiB keys and dense
hierarchical 480-byte shared fields, both with same genuine suffix
paths. Compare baseline, no-alias scratch retention, already
qualified prefix alone, and both together. Ordered root and page
parity, forced flush validation and reused caller buffers plus stock
checkpoint and portable snapshot normal/race. Hold retention unless
added benefit survives realistic and mixed controls; no alias change.
