# MA1014: confirm the target filter on independent large and dense inputs

All 64 held-out planner runs produced the byte-identical stock record and frame programs and restored exact originals. Four rotated comparisons. The selected 128 KiB-gated arm keeps the 42 KiB small gzip on stock and is active on the other three groups.

| Holdout | Stock → gated planner CPU | Stock → gated preparation allocation |
| --- | ---: | ---: |
| Real curl release pair | 2.024 s → 0.291 s (0.140× paired) | 163.20 → 29.04 MB |
| Unrelated public archives | 160.3 → 52.4 ms (0.321×) | 22.19 → 7.68 MB |
| Dense stored gzip, near-identical source | 135.9 → 31.8 ms (0.234×) | 37.87 → 7.69 MB |
| Small gzip cutoff control | 3.72 → 3.60 ms (0.981×) | 2.37 → 2.37 MB |

On curl the exact source index fell from 6,784,894 to 239,333 keys and still selected the same 13,854 copied bytes. The dense case retained the same 735,774 copied bytes. Ungated small also won on this one control, but the conservative threshold avoids extending the recommendation from a single tiny fixture. Stock A/A medians ranged 0.946–1.036×. Select the two-probe gate for clean MA1018 qualification. No output-format, storage-size or service-throughput gain is claimed.
