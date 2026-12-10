# MA1058: exact small scoring and narrowing probes

Two independent mechanisms, plus normal-half integer conversion. No new representation. Legacy scoring Float64 and narrowing result bytes/acceptance matched on widths, binary patterns and rounding boundaries.

- Avoiding materialized key residual/exponent arrays allocated zero for the score; 2,048-word cases saved 6–10 KiB and took ~0.54–0.74× first control. At 65,536 words the fused version was consistently slower. Keep it only as a small-ranking candidate, not in full evaluation.
- A short prefix test avoids ~32 KiB of allocation when narrowing fails immediately. Benchmark helper slowed accepted BF16 cases; don't replace its existing tight loop. Exact normal F16 bit conversion cut the accepted 64 KiB control to ~0.19–0.23×, retaining the old roundtrip for unusual values.
- Next qualify only bounded sample ranking, an early first-word reject and the exact normal-half arm; preserve all checks and stored bytes.
