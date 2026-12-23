# 175: Native volume extent cursor avoids suffix scans

Independent DF143 engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. DF140 volume export and extent listing calls volView.next to skip sparse regions. Previously it called volClip on every overlay run with an unbounded upper window. volClip finds the first row by binary search, then scans the entire remaining run, and can clone that suffix if the cursor lies inside a row. Only the first non-hole row is required. Replace the clip with the same binary search by end, then inspect the first non-hole row and clip its start using max(start,b). Tree traversal, overlay precedence, data reads and the exact allocation/hole semantics remain unchanged; next is still only a conservative possible-allocation cursor before the full merge.

Actual native volume creation, initial 32 rooted extents, then 512/2048/3584 additional overlay rows with 16KiB and 128MiB stride. Mixed actual CLDR/CRD 4KiB blocks, explicit zero and discarded initial holes. Sparse arm adds a long zero range crossing three 64MiB extent windows. Each arm closes/reopens, enumerates exact independent extent model 12 times, reads every expected allocated block and verifies native deep. Two interleaved rotations per arm, plus stock setup. Median wall of 12 native enumerations:

| Rows | Spacing | Stock | Candidate | Reduction |
|---:|---:|---:|---:|---:|
|512|16KiB|0.672ms|0.485ms|27.8%|
|512|128MiB|6.638ms|4.379ms|34.0%|
|2048|16KiB|1.499ms|1.142ms|23.8%|
|2048|128MiB|27.686ms|10.526ms|62.0%|
|3584|16KiB|1.278ms|1.311ms|−2.6%|
|3584|128MiB|71.634ms|16.817ms|76.5%|

Sparse 3584 rows: about 4.26x faster extent enumeration, near-identical remaining allocated bytes (7.433→7.431MB) and identical exact result. Dense control roughly unchanged in largest case; small timings are noisier. No claim for full volume byte export wall or remote throughput. 24 interleaved native lanes passed, stock setup six more; exact source and compiled producer identity pass. No G1 claim for standalone tests and no full gate or cumulative integration.

Accepted independently: focused race on the 2048-row sparse case with four concurrent extent scans passed, in addition to exact ordinary/reopen/verification evidence. Independent patch replay gives blob 35c0f0291c2449dd6f9eeb214e4d7ea735fbdbda, matching the compiled candidate. No new cache or altered protection contract.
