# LR122: copy sparse verified raw views only into already owned space
A packed mixed run must keep its entire stored buffer while any raw result aliases it. Compare MA185's preview baseline to moving those already-verified raw views into unused capacity at the end of the decoded arena (no new allocation), and to allowing a pooled replacement when its rounded capacity is at most one-quarter of the original. Every complete and unaligned GET proof recomputes SHA of exactly the same bytes. Close also drains a fully unconsumed queue.

| Whole first window on ext4 P4 | Baseline encoded MB | Arena-slack encoded MB | Optional pooled encoded MB | Raw bytes copied |
|---|---:|---:|---:|---:|
| Raw only | 9.44 | 9.44 | 9.44 | 0 |
| Alternating raw/encoded | 5.24 | 5.24 | 5.24 | 0 |
| Synthetic sparse raw | 3.15 | 3.15 | 0.79 | 632,110 pooled |
| Curl TAR plus small opaque release portions | 1.31 | 0.26 | 0.26 | 154,544 into arena |

Twelve alternating samples per mode; held decoded capacity unchanged. The constructed real mix was 32.30 → 30.98 ms with arena slack, and sparse raw 30.18 → 29.84 ms with the optional pool. These are fixture medians of local verified readers, not signed HTTP latency, kernel cache measurements, or process RSS. Raw-only and conventional mixed controls copy nothing. The release-derived mixed case passed under -race.

**Verdict:** qualify only borrowing existing decode slack in MA186. The optional replacement buys more synthetic savings but adds a new checkout and more copy bytes. MA185's separate pure-compressed preview remains unselected; its early release does not participate in the mixed runs counted as gains. Retain existing raw shapes and signed latency controls before promoting anything further.
