# MA1123: do not select repeated projected-row avoidance

Reused the segment already projected for a range overlap in the actual page decode instead of inflating it again. Local paired receipts matched source bytes and physical fetch statistics for 72 4 KiB reads (24 per fixture). Projection calls halved: wide plain 532→266, wide Snappy 892→446, real V2+Brotli 90→45.

Four signed comparison rounds per file checked 1,296 exact timed reads in each normal/race run, plus whole-file controls and Verify. Normal median allocation ratios were 0.993×, 0.985× and 0.972×. CPU ratios were 0.922×, 1.060× and 0.973×; no consistent improvement. The allocation effect is too small for another production-path change here, even though the local mechanism is real. **NEGATIVE_WITH_EVIDENCE** for rollout, not a statement about all projected data; preserve the reproducible bench and keep MA1124's separate, larger transient-state finding.
