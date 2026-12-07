# MA315: Unused LZRC distance prices aren't the dominant encoder cost

**Not selected.** Out-of-horizon match lengths do not use any distance
price; a match touching only a subset of length states doesn't use the
other entries. Compare the same relaxations with two schedules: initialize
only actually needed price states, or group each run of same-state edge
lengths and remove the state-index calculation from its inner loop.

| Input / priming | Dist-price entries all → used | Grouped / stock | A/A | Narrow / stock |
|---|---:|---:|---:|---:|
| Go runtime source / cold | 436,296 → 214,295 | 1.020 | 1.029 | 1.005 |
| Go runtime source / primed | 245,684 → 118,299 | .982 | .997 | .989 |
| Parquet / cold | 38,236 → 14,959 | 1.120 | 1.086 | 1.090 |
| SST / primed | 193,092 → 80,466 | 1.000 | .997 | .968 |
| Mixed / cold | 90,948 → 47,775 | .964 | 1.025 | 1.062 |
| Tool binary / cold | 272,480 → 134,529 | .934 | .962 | .959 |

14 authentic/synthetic lanes, five matched rotations per lane. Counts
described a real amount of redundant work, but conditional loops did not
deliver a robust whole-encode improvement. Every fixed-length and
bounded-output arm stays byte-identical, including exact acceptance at
output limits. Actual decoding is also exact. No codec changes deployed.
