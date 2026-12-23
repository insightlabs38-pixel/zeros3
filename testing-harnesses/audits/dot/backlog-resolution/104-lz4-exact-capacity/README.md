# MA82-02: bounded exact LZ4 output capacity

Independent owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e` / engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. The existing exact block rebuild reserves about half the decoded block even when only two sequences represent a highly repetitive MiB. The candidate preprices the output capacity with an at-most-64-sequence pass, only using that estimate if the sequence lengths cover exactly the input. The existing literal, sequence, offset, match-data, and final coverage validation still runs unchanged. No grammar, accepted content, encoder policy or digest semantics changes. Long sequence lists retain the incumbent allocation strategy.

## Actual producer evidence

System liblz4 1.10.0 produced fourteen independent fast/HC blocks over authentic ZeroS3 source and HDFS/Linux logs plus controlled periodic, repeated, long-literal and deterministic random cases. Source and compressed SHA-256 values are pinned in the production artifact. Native decode and exact rebuild matched the external input byte for byte in every arm. Each matched capacity/heap allocation timing arm ran as a separate process in ABBA order.

| Case | Decoded bytes | Native serialized bytes | Stock allocation/call | Candidate allocation/call |
|---|---:|---:|---:|---:|
| 1 MiB repeated | 1,048,576 | 4,122 | 532,480 | 4,864 |
| 1 MiB periodic | 1,048,576 | 4,138 | 532,480 | 4,864 |
| 64 KiB random | 65,536 | 65,794 | 114,688 | 73,728 |
| Long literal + repetition | 250,000 | 130,995–131,182 | 294,912–294,915 | 131,072–139,265 |
| Authentic source/logs | 65,536–1,048,576 | variable | unchanged at dense sequence counts | unchanged |

A native history-linked block reconstructs exactly from the separate preceding payload and the wire is 266 bytes; capacity falls from 32,786 to 266. The largest allocation reduction is 99.1% in the deliberately favorable low-sequence cases, not a claim about all real workload distributions. CPU generally improves in these favorable controls but real dense producer traces are noisy and retain stock behavior.

## Qualification and disposition

Accepted as a narrow independent native memory optimization. Ordinary and outer-retire rebuilt engine tests pass all fourteen C producer inputs, linked native decode, and 216 valid geometry controls spanning the 64-sequence guard and extension boundaries. The compiled producer identity test passed in both modes. A targeted race build/run of geometry controls passed. The outer-retire configuration is a control on native codec tests, not a claim of complete store lifecycle qualification. No assertion or match proof was relaxed.

Reproduce with liblz4 1.10.0, Python fixture script, pinned corpus root, Go 1.27.0, changes.patch (and derived-owner.patch for this exact owner pin). Set ZEROS3_LZ104_ROOT to the generated fixtures and ZEROS3_LZ104_EXPECT_EXACT_CAP=1 on candidate only. Retain real-source controls; do not infer low-sequence frequency from the repeated-byte synthetic case. No cumulative work.
