# MA884: signed DF64 SST ranges confirm the metadata-path win
2,268 actual signed local 206 responses were exact (body, length, and Content-Range) and confirmed by native SST counters. Five fixtures, nine input/width lanes, seven rotated rounds. Same DF64 build, same stores, current default stream buffer; the only tested choices are original two-parse, checked assembled parse-once, and MA879 split-head parse-once. No new cache or transfer of timing from DF63.

| Fixture | 4 KiB split CPU / allocated bytes vs DF64 original | 64 KiB split CPU / allocated bytes |
|---|---:|---:|
| wide raw | .546 / .513 | .598 / .551 |
| wide Snappy | .565 / .511 | .848 / .601 |
| source-derived curl | .681 / .514 | .721 / .625 |
| source-derived nginx | .678 / .637 | .908 / .805 |
| 75-block hard LZ4HC | 1.006 / .926 | not large enough |

All 28 paired 4 KiB CPU comparisons on the four larger fixtures favored split parsing. Against the intermediate checked assembled parse-once arm, the extra split stage cut allocated bytes by another 11–27% on the 8 large input/width lanes, but CPU timing was closer and not universally better. The narrow control has no reliable CPU gain. These are local signed service measurements, not a cloud/network throughput claim. [MA879](../MA879/RESULT.md) is the actual non-instrumented patch.
