# 206: native exact layer/head-selective tensor storage layouts

**Held research mechanism, no engine change.** F44 layer- and head-selective fetch. Exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. This is a local CPU/storage geometry study: real scientific numeric array bytes shaped into 512 tokens ×16 layers ×8 heads ×256 bytes, **not actual model KV values or GPU serving**. Six native object layouts: token-major, layer-major, head-major, separate layer objects, and 64-token tiled layer/head-major. Same exact source logical bytes, 16MiB total per layout. Native ordinary storage, reopen, exact native range read, independent canonical row oracle and deep verification. Four workload shapes (full, two layers, two heads in two layers, final32 tokens); exact ranges and adjacent coalescing with hard 4x/16x requested-byte budget (skip duplicate arms). Three repetitions. No network latency, compression ratio or model-quality claim.

Actual native file allocation of all six stores was very similar: 16,830,464 bytes token/layer/head/tile-layer, 16,834,560 tile-head, 16,887,808 per-layer sharded. Each one-object native layout retains 16.80MB raw packs; sharding adds only 57KB on this fixture. Local median milliseconds and call count for exact selected bytes:

| Layout | Full (ms, calls) | 2 layers (ms, calls) | 4 heads (ms, calls) | Recent (ms, calls) |
|---|---|---|---|---|
| token-major | 22.319, 1 | 4.882, 1024 | 8.729, 2048 | 0.277, 1 |
| layer-major | 23.831, 1 | 2.927, 2 | 4.745, 2048 | 3.918, 16 |
| head-major | 23.359, 1 | 3.496, 2 | 0.458, 4 | 4.594, 128 |
| layer-sharded | 20.286, 16 | 1.849, 2 | 4.101, 2048 | 0.479, 16 |
| tile-layer | 26.011, 1 | 7.906, 16 | 4.161, 2048 | 2.093, 16 |
| tile-head | 24.884, 1 | 4.180, 16 | 0.446, 32 | 0.851, 128 |

Coalescing explicitly trades read volume against calls. Token layer selection 1024→16 calls with ~7.9x requested bytes and nearly unchanged local wall (4.88→4.81ms); token head selection with 3x bytes 2048→1024 calls, 8.73→3.13ms. Layer-major head selection at ~4x bytes 2048→2 calls, 4.75→0.78ms. Tile-head recent at 1.98x bytes 128→2 calls, 0.85→0.38ms. Head-major recent at 14.1x bytes 128→16 calls actually regresses 4.59→14.25ms. Requested bytes are logical range lengths, not measured device or network I/O. Warm local results and potential large remote request overhead must be distinguished.

Evidence favors explicit layout based on expected access. Tile-head balances selective heads and recent windows; layer-sharded fits layer-streaming. A prefix-chunk sharded layout and cross-prefix reuse still need actual native footprint/first-layer tests; 207 is the separate follow-up.

Primary motivation:
- [LMCache, 2025, §§4.1–4.2](https://arxiv.org/html/2510.09665v1) batches small KV pages and overlaps per-layer transfer with GPU computation.
- [LMCache layerwise docs](https://docs.lmcache.ai/v0.3.7/kv_cache_optimizations/layerwise.html) describe retrieval generators and layer-wise loading rather than waiting for complete transfer.
- [ObjectCache, 2026, §§3.1–3.6](https://arxiv.org/html/2605.22850v1) evaluates fixed-shape prefix-chunk ordering, layer aggregation and bandwidth scheduling on a real RDMA/GPU testbed. This local experiment does not reproduce their networking or inference results.

Reproduce on exact DF143 engine plus retained test/helper, with actual arrays108/fixtures/{hold,dev} binary corpus, run TestBacklogKV206Selective. Initial harness call passed a range length where native helper requires exclusive end; corrected before the successful panel. The first harness had exit2, retained as a receipt; final build and all actual layouts pass. No production code changed.
