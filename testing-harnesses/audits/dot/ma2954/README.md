# MA2954 · Retained heap scales with the staged legacy frame vector

On exact MA2951, sample post-GC live Go heap at fixed durable
group-write boundaries, with three ext4 many-piece input sizes.
This deliberately forces GC and does not time the command.
Samples are not peak RSS or a physical I/O counter.

| Legacy bodies | Serialized record bytes | Largest sampled heap delta |
|---|---:|---:|
| 512 | 1,713,664 | 1,822,208 |
| 2,048 | 6,854,656 | 7,477,168 |
| 4,096 | 13,709,312 | 14,868,704 |

After regroup and GC, retained heap was much closer to the initial
heap in each case. This identifies a still-live working set beyond
the earlier cumulative-allocation reduction. The native group
layout, tomb shadowing and all 144 signed reads were exact.
A two-pass prototype is justified for the widest fixture only;
LR827 rejects extrapolating the idea to tiny records.
Reproduce: `bash ma2954/run.sh`.
