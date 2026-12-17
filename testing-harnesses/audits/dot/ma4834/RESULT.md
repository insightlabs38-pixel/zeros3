# MA4834: exact length saves client memory, costs a server prepass

Prerequisite MA4828 bounded response serializer in all three arms on pristine owner; declared length tested only on wide responses. Three rotated repetitions per legacy/paged and 0/64/24,000-row shape, in ordinary and race binaries. Same 6,288,196 response bytes per arm on the wide fixture; all normal/race signed bodies, small controls, and TLS early-close checks passed. No protocol or default change is selected.

| Lane / 24k layout | Control A / exact / Control B median allocated MB | Median elapsed ms A / exact / B | Exact faster than both |
|---|---:|---:|---:|
| Ordinary legacy | 37.38 / 28.99 / 37.37 | 64.81 / 66.31 / 55.46 | 0/3 |
| Ordinary paged | 47.34 / 38.95 / 47.34 | 69.37 / 81.94 / 70.19 | 0/3 |
| Race legacy | 46.86 / 38.48 / 46.66 | 1423.28 / 1284.74 / 1054.53 | 1/3 |
| Race paged | 57.99 / 49.52 / 57.79 | 771.87 / 879.22 / 869.73 | 1/3 |

Wide ordinary savings are 8.39 MB of combined local process allocation when the client's existing length-aware reader skips concat. No separate RSS, network latency, or general speed claim. The first-pass length scan is not free. Share an already available canonical byte count or reuse verified row bytes before retesting a default. The focused experimental gate passed; no cross-build or authority claim for this optional prototype.
