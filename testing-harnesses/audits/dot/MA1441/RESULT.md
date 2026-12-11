# MA1441: prepare the standard DEFLATE writer only if needed

Prepared-context records at or below 4 KiB never need the standard writer. A standalone patch moves its allocation to the existing standard path, with no changes to coding thresholds, byte formats, or the separate preset dictionary writer. A paired test compared codecs and encoded bytes of 1,458 outcomes across default, blocked and native modes; eight focused normal tests passed.

| Fresh compressor, seven interleaved pairs | Stock allocated bytes | Delayed allocated bytes | Delayed timing |
|---|---:|---:|---:|
| No records | 748,368 | 208 | 7/7 faster |
| Five small records | 870,784 | 122,624 | 7/7 faster; median 467→155 µs |
| Three large records | 1,160,528 | 1,160,533 | 2/7 faster; median +2% |
| Five small followed by three large | 1,277,852 | 1,277,824 | 1/7 faster; median +9% |

This is a credible saving for known small-only or unused compressors. It is **not yet a blanket constructor improvement**: the mixed cohort regressed in this bracket while allocating the same amount. Preserve the standalone experiment; retest cold-first versus mixed, and check how often complete production batches avoid standard DEFLATE.
