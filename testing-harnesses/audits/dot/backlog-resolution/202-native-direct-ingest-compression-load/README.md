# 202: direct pack compression under paced and concurrent ingestion

**Held policy opportunity.** DF130-I2 asks when compression at ingress is preferable to raw ingestion followed by maintenance. Existing native directPackCompress ablation (no source/default change), actual owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d and engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. 16MiB real CLDR concatenated structured source per client (disjoint consecutive ranges for two clients), genuine precompressed gzip file control. Native reads paced in-process to 20 or 100 MiB/s per client, or unpaced. Two alternating repeats each arm, 36 total, actual native packed bytes and process user+system CPU. Verify exact complete object SHA and deep store; all pass.

Median wall / process CPU in ms; two reps are not robust enough for small throughput decisions:

| Family | Clients | Pace MiB/s | Raw wall | Compressed wall | Raw CPU | Compressed CPU |
|---|---:|---:|---:|---:|---:|---:|
| text | 1 | unpaced | 43 | 316 | 80 | 386 |
| text | 1 | 20 | 905 | 837 | 360 | 213 |
| text | 1 | 100 | 170 | 201 | 100 | 198 |
| text | 2 | unpaced | 289 | 217 | 617 | 431 |
| text | 2 | 20 | 818 | 955 | 699 | 832 |
| text | 2 | 100 | 172 | 228 | 207 | 430 |
| gzip | 1 | unpaced | 55 | 116 | 102 | 165 |
| gzip | 1 | 20 | 831 | 996 | 400 | 373 |
| gzip | 1 | 100 | 167 | 218 | 109 | 211 |

Actual pack bytes: one text 16,785,297→1,321,040 (-92.1%); two text 33,531,387→2,966,257 (-91.2%); gzip 16,803,914→16,756,994 (-0.28%), stable across paces. The one-client 20MiB/s compressed times were 837/838ms vs raw 810/1000ms; theoretical input time is 800ms, hence compression adds little beyond slow input in this lane. Raw CPU outliers (89 and631ms) mean no credible CPU improvement. Two-client unpaced raw wall 120 and458ms is similarly noisy; no claim compression increases saturated throughput. Other lanes give clear risks of CPU and tail cost if enabled unconditionally, especially incompressible input.

Keep stock policy. Good potential for a narrowly measured dynamic per-request choice when verified locally suitable compressibility, spare cores and pace align; merely reading slowly does not prove idle CPU, two slow senders can still saturate CPU. Avoid changing policy globally. Candidate admission needs source-read wall and process capacity signal, holdout transient workload shifts, mixed content, and actual maintenance rewrite/write-cost measurements; current study is in-process pacing, not network or end-to-end write amplification.

Reproduce with exact native owner source plus retained test. Set ZEROS3_LZRC131_ROOT to corpus root containing ingest84/corpus/real-cldr-crd-concat and ext94/exact-image-cache/a3.ext4.gz. Run TestBacklogIngest202Load. Raw outputs preserved; native default unchanged.
