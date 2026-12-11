# LR480: populate the ranked live-manifest table during verification

Prototype comparison: verified key-ordered insertion in an extra late pass (LR478), versus inserting into the existing manifest table immediately as each mark result is accepted. Both arms keep the same decorated sorter, hot batches, and source limit. Four paired real rewrites per fixture; output pack IDs matched, sampled visible GETs matched, and all stores passed deep verify.

| Case | Late → in-mark median repack | Allocation | In-mark faster |
|---|---:|---:|---:|
| 8,192 roots, full | 0.733→0.884 s | 149.30→149.73 MB | 1/4 |
| 16,384 roots, one source | 0.170→0.156 s | 62.12→62.64 MB | 3/4 |

The extra late pass is avoidable, but earlier insertion didn't improve both fixtures. No production table-order or verification change selected. Keep LR477's simpler verified projection for the experimental layout and stop optimizing rank bookkeeping until a broader workload makes it the actual bottleneck.
