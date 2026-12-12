# LR587: compact routing and bounded windows after authority expiry

DF79 engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Follow LR586 by sorting ordinals rather than copying full SHA and locator records, allocating read buffers for actual window lengths, and comparing a 256 B gap limit to strictly contiguous frame windows. An additional sparse stage expires all but 77 of the initially 768 native authority pins. This is a stable-snapshot scratch-store experiment, not a live reader change.

All 84 readout vectors and 34,412 individual metadata answers matched. The stock grouped-frame checks and normal retained-object verification were unchanged.

| Stage | Stock calls/bytes | Compact, ≤256 B gap | Compact, no gap | Stock → no-gap elapsed ms |
|---|---:|---:|---:|---:|
| Dense | 768 / 75,944 | 5 / 75,944 | 5 / 75,944 | 0.720 → 0.367 |
| After expiry | 384 / 38,006 | 4 / 50,354 | 130 / 38,006 | 0.268 → 0.198 |
| Sparse | 77 / 7,682 | 77 / 7,682 | 77 / 7,682 | 0.054 → 0.058 |

The compact no-gap variant allocated 250,432 B dense and 102,000 B after expiry (12% and 27% below stock), reversing the fixed-buffer allocation penalty. After expiry, a modest byte-expansion allowance could trade 32% more returned bytes for many fewer calls. Sparse input still needs a fallback rather than unconditional sorting. None of these file-boundary counters is physical disk traffic, and the stable fixture says nothing about writer latency or reading a group after concurrent replacement.

No engine patch. Add the test to pinned DF79 and run `go test -short -v -count=1 -run '^TestLR587GroupedMetadataBoundedWindows$'`; use the included native receipt to compare with LR586.
