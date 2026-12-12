# LR613: Directory retirement does not erase allocation or the census tradeoff

[Paper notes](PAPER-NOTES.md) connect fixed-image CoFS, RubikFS locality,
and sparse-layout caveats from RASK with the bounded inventory design.
In a local scratch ext4 control, create 128 roots in a new directory or
retire all but 128 out of 8,192. Exact membership is identical; directory
allocation was 12,288 vs 561,152 bytes. The measured phase only selects
and opens matching names. It does not read or authenticate root contents.

| Directory | Live-key probe set | Individual open wall | Bounded census wall |
|---|---:|---:|---:|
| Fresh 128 | 256 | 0.230 ms | 0.260 ms |
| Retired to 128 | 256 | 0.202 ms | 0.282 ms |
| Fresh 128 | 4,096 | 4.107 ms | 0.176 ms |
| Retired to 128 | 4,096 | 4.056 ms | 0.205 ms |
| Dense 512 | 4,096 | 3.759 ms | 0.605 ms |

Nine warm paired repeats; the growth in ext4 metadata allocation is not
a measured growth in device reads. Fallback after a probe-limit hit costs
extra work at small live-set sizes, so a directory scan is not a default
lookup substitute. This establishes direction for the static fixture,
not a cross-process snapshot contract.
