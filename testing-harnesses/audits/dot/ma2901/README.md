# MA2901 · Typed scan scratch beyond raw-buffer reuse

Replayed real sealed DF91 frame bytes under 1%, 10% and 40% live
selection. Same CRC checks, ordered typed entries, survivor bytes
and ownership; both arms already reused the raw buffer and kept
independent bodies. Typed scratch cut allocated bytes 91%, 86%
and 73%; CPU 70%, 65% and 39% in the paired medians. All 21
pairs improved on both metrics. These are repeated reclaim kernel
scans, not live store compaction timings.

[MA2907](../ma2907/PLAN.md) compares the bounded variant against
the sealed MA2899 raw-buffer implementation in true native
compaction. Reproduce here with `bash ma2901/run.sh`.
