# MA1891: Combined verification and parity resource patch

**Verdict: EFFECTIVE in the measured allocation lanes.** Exact DF79 pin:
`22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, source blob
`5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Combined tested blob
`1f9d232f9a59ed9e7fb948b58a13d04fc89456c2`.

This one source patch joins the selected ordinary Verify and sealed scrub
buffers (MA1870), parity sizing and SHA-state reuse (MA1880), and private
serial authority scratch (MA1889). It does not combine experimental
worker policies, sparse rep joins, directory cleanup or new parity
formats. It does not include the carry portfolio.

| Scope | Selected independent allocation comparison |
|---|---:|
| Verify 64 KiB raw | 80.07→0.66 MB |
| Verify 64 KiB DEFLATE | 82.46→2.20 MB |
| Sealed scrub small DEFLATE | 12.22→1.85 MB |
| Restore 32 KiB exact pack | 9.74→0.37 MB |
| Whole Verify, 28 small authority bodies | 17.53→10.54 MB |

These figures are cumulative allocation in independent qualification
workloads, not additive, shed peak RSS, or a latency promise. This
integrated patch qualified exact store reports, parity bytes and
restore, 108 signed ranges per build, eight targeted tests, seven race
checks, two Linux builds and an exact zero-fuzz apply. Producer sums
and all format and integrity gates are unchanged. Use
[`verify-all`](../REPRODUCE-DF79.md) from a fresh checkout.
