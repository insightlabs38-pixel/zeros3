# MA2318: actual range-cache candidate at equal cache budget

Tests the MA2317 candidate at DF82/83 0796cc9ed88035b0f0ab2eb330faddd6a65dd936. One Boolean disables the reservation before store open for both controls; otherwise candidate code is unchanged. Served bytes, exact signed statuses and applicable range headers were checked against original fixture data. Underlying backend is the 100 Mbit/s shaped loopback fixture, not a WAN/cloud measurement. nginx and zstd releases; three interleaved repetitions, candidate plus two stock labels, 2 and 8 MiB total cache, five waves of 48 reads per cell, eight clients. Disk cache disabled. 25,920 responses matched.

| Trace | Remote bytes saved | Remote GETs saved | Cumulative wall saved |
| --- | ---: | ---: | ---: |
| Same 4 KiB spans | 11.3–19.7% | 15.4–24.6% | 28.5–44.4% |
| Bursty repeats/rotation | 5.3–8.4% | 7.3–9.8% | 6.6–22.8% |
| Rotation | 0% | 0% | No consistent change |

Ranges above span source families, budgets and each stock label using the median of three paired ratios. The A/A rotation spread reached 22% in cumulative wall on one lane, so the range-cache timing there is inconclusive. The first wave did not save backend transfers. The subsequent same-span wave eliminated stock’s promotion-related remote transfers; later waves benefited without another transfer even in the control. Range-cache charged high-water was 262,016 B, capped at 262,144 B carved from the same total. This is not a claim about all cache mixes, RSS, or end-to-end WAN tail latency.

Reproduce with pinned DF82/83 launcher, MA2317 and these files; run `bash ma2318/run.sh`. Raw log: concatenate `raw/native.log.gz.b64.part-*` in lexical order, base64-decode and gunzip, then compare against `raw/native.log.sha256`. `python3 analyze.py raw/native.log` asserts the expected matrix and reports paired ratios.
