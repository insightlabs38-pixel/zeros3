# Direct native piece-boundary iteration

**Accepted independent native patch**, exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Exact replay engine d33b777d92ca3f1f02c294cb17f1b04cc72afc06.

The existing native piece splitter parsed the envelope and copied all frame lengths into a second slice, then iterated it to compute boundaries. Direct iteration of the already parsed header and frame records preserves every alignment condition and raw fallback. Capacity is a bounded lower estimate from raw piece size rather than repeated growth; the final authPiece vector reserves the exact known boundary count. Existing parser, bounds, cancellation, batch staging, flush, and digest semantics unchanged. Empty output retains nil semantics.

Four alternating timed pairs per valid input, direct stock-oracle boundary function retained verbatim in the test. Actual source-to-source native delta uses three frame targets (4/64/256KiB), native literal envelopes use compressed ext4 image data, controls include raw source, gzip and sizes around a piece. The native envelope decoder reconstructed exact source/plain SHA before the panel. Actual CAS writes verified complete exact piece boundaries, SHA, bytes and order, then repeated reads after reopening. Normal and race tests pass all eleven cases and candidate compiled DF45 producer identity.

| Lane | Iterations | Median split ms stock/candidate | Allocated bytes stock/candidate |
|---|---:|---:|---:|
| Source raw | 2048 | 1.49 / 0.46 | 8388608 / 2883584 |
| Gzip raw 16 MiB | 2048 | 4.17 / 1.22 | 16777216 / 8388608 |
| Source delta, 4KiB target | 8192 | 49.39 / 43.24 | 103940096 / 88080384 |
| Source delta, 64KiB target | 8192 | 23.80 / 19.16 | 51511296 / 44040192 |
| Source delta, 256KiB target | 8192 | 5.28 / 4.94 | 12451840 / 11010048 |
| Gzip literal envelope, 4KiB target | 2048 | 3.90 / 2.64 | 16957440 / 12845056 |

Wall and allocation gains dominate for raw large pieces; parsed-header allocation remains the larger cost for source deltas. Timings are splitter-only, not total migration latency. No changed representation or claimed disk savings. Independent source map and compiled identity updated. Initial fixture helper double-added absolute frame offset, so initial failure is retained; corrected final test uses frame absolute offsets, not a parser change.

Reproduce with native.patch and included test files against exact owner, Go1.27 GOMAXPROCS=2; set ZEROS3_BACKLOG_232_ROOT to verified fixture root. Run TestBacklogAuth232PieceBoundaries and TestDF45ProducerIdentity (final normal oracle and race run). No combined requalification.
