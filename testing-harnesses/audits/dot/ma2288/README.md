# MA2288: ordinal sampling instead of copying descriptors
DF82/83 engine `649a7525`, native Go 1.27. The planner counts the eligible digest partitions, then picks original filtered ordinals floor(i*n/k) directly. It preserves the exact context bytes, read order and error handling. The stock path copies three descriptor arrays before making the same picks. Six rotated A/B/A rounds each, 90 native trials. Ratios are medians of paired ratios.

| Lane | Allocated bytes candidate/stock1/stock2 | Process CPU |
|---|---:|---:|
| 1,024 small | .969 / .969 | 1.017 / .972 |
| 1,024 small plus 8,192 large | .895 / .895 | 1.001 / .983 |
| large only | 0 bytes vs 393,216 | .440 / .406 |
| 63 small plus 8,192 large | 0 bytes vs 401,408 | .298 / .452 |
| with synthetic source read misses | .969 / .969 | 1.002 / 1.060 |

The real larger descriptors address windows from the pinned nginx release TAR; DF83 JSON supplies small objects. All qualifying cases produced the same 16 KiB dictionary, and the exact sequence of 756 attempted digest reads matched, including the lane with failures. Nonqualifying lanes made no reads. The mixed path saved 537,856 allocated bytes (about 525 KiB) per planner call, without the timing regression seen for MA2284's raw two-pass descriptor copies; mixed CPU is still near parity. No claim about full ingest, pack savings, or source I/O. Run `bash ma2288/run.sh` from the audit harness root.
