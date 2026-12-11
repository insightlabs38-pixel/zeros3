# MA1451: when does the sparse cold trainer actually run?

Group real ZeroS3 CDC records from four pinned public releases into 1/2/4 MiB logical bins. Replay the stock cheap LZRC preview gate and the exact DEFLATE-based dictionary sampler. This models candidate input, not a published pack's actual grouping, device I/O, or production frequency.

| Workload shape | Large-target groups | Sparse after preview | Non-sparse outcomes |
|---|---:|---:|---|
| Compressed archive objects | 20 | 0 | 18 early bypass; 2 insufficient training |
| Same archives with real small source sidecars | 20 | 12 | 8 early bypass |
| Extracted release members | 55 | 0 | 55 dense |

The sparse gate occurred at all three nominal sizes, four groups each, but exclusively in the explicitly mixed scenario. Pure compressed inputs do not need the sparse optimization when the stock preview or minimum-sample check already avoids allocating a trainer; extracted input overwhelmingly needs dense training. The exact sparse implementation remains a useful optional candidate for a confirmed mixed-cold workload, not a priority default.
