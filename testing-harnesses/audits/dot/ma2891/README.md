# MA2891 — Fused seal append still helps with real ext4 sync

Compared descriptor/payload reserve already sealed in MA2889
against the fused writer, using identical authentic pre-seal
prefixes and timing actual native agSeal with the WriteAt and
fsync included. Every one of 84 finished ext4 group files matched
the original real sealed file byte-for-byte.

Fused append used 0.542× CPU, 0.863× wall and 0.309× allocated
bytes versus reserved encoding. CPU/wall improved six of seven
pairs, allocation all seven. This is a selected durable seal
operation, not Put latency or mixed-load p99.
[MA2897](../ma2897/PLAN.md) qualifies a standalone worker-free
patch under the exact DF91 producer stamp.
