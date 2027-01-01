# Beyond DF256
- A batch is close to Arrow's record batch: an IPC stream of a relation would let pyarrow, Polars and DataFusion read a pinned scan without JSON.
- Facts are made by decoding what a scan decodes anyway: a scan that reads all of a column could leave them behind at little cost.
- Page indexes (offsets and bounds by page) are not used; for sorted files they would save headers and pages where facts only know row groups.
