# LR89: frozen static recipes for log storage

**PROMISING for cold archives; no default or engine format selected.** A 64 KiB independent extent uses literal skeletons and exact digit columns with bounded raw/BCD/delta options. Unselected extents fall back to the stock encoding. No executable recipe is loaded. The development search was frozen before independent log inputs were acquired.

| Held-out domain | Best same-extent reference | Recipe with same reference family | Change |
|---|---:|---:|---:|
| Apache | 9,837 B | 6,646 B | −32.4% |
| OpenSSH | 15,075 B | 12,237 B | −18.8% |
| HDFS | 51,099 B | 51,099 B | unchanged |

References use best raw/DEFLATE-6/Zstd-6 for each frame; recipe includes carrier, size varint, pack header, record/index and literal escapes. A tougher comparison adding XZ-6 and Zstd-19 still retained −18.6% Apache and −11.1% OpenSSH with the native DEFLATE recipe plus a per-frame fallback to that tougher reference. The native-only case is 10,972→6,646 B Apache and 17,560→12,847 B OpenSSH. Engine source and entropy controls stayed on the incumbent. At 4 KiB framing Apache/OpenSSH strong-baseline gains were under 0.5%; at 16 KiB they were about 16.1%/9.7%. Do not infer the 64 KiB result for tight-range workloads.

An independent Go decoder reconstructed every vector exactly (23 frames, five families), including all seven chosen recipe frames. Native comparisons use the actual ZeroS3 DEFLATE path and hash each whole extent equally. The initial recipe took 1.93–2.03× the native reference wall; a direct digit-pair decoder improved that to **1.805× Apache / 1.794× OpenSSH** (12 pairs). Pre-expanding columns did not win overall and adds up to another 64 KiB of buffered digits per decoder. CPU profiling attributed roughly 31% of the initial OpenSSH lane to digit reconstruction, apart from verified SHA and outer inflate.

A serial bytes-plus-CPU estimate breaks even near 31 MB/s Apache and 24 MB/s OpenSSH using native size differences and paired decode cost. It is not an HTTP benchmark and excludes overlap, request latency and cache behavior. A real cold candidate must beat a wire benchmark before any format proposal. Keep the static lab, stronger baselines and negative controls instead of promoting on byte count alone.

Normal and focused race tests passed for the compiled grammar. No downloaded code ran, no engine changed, and no raw dataset is published. See SOURCES.md for full-paper review and the pinned inputs.
