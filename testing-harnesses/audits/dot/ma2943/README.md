# MA2943 · Qualified CRC-only validation for sealed zero-current victims

After the ordinary victim read, construct no typed frame rows only
when the same sealed group is still indexed with zero deciding
bytes and every CRC, boundary, seal/footer and frame-byte count
is accepted. Recheck identity and zero live bytes; otherwise use
the unchanged stock parser and winner checks. Legacy tomb cleanup,
retirement ordering, locks and syncs stay in their old path.

The exact MA2931-based patch passed nine normal and nine race
groups with 60 exact signed reads per native phase, including
real repeated history, unrelated live bodies,
group faults and the online/cross-process lifecycle controls. Both Linux builds
passed. Group contents and reports matched; this keeps every
victim read and is not an I/O reduction.

[MA2936](../ma2936/README.md) is the native performance source:
53% fewer allocated bytes in the repeated fixture and 14.5%
with 4,096 unrelated live records. This is authority compaction,
not whole Repack. The complete patch includes MA2931, with one
source stamp against original DF91. Replay: `bash ma2943/run.sh`.
