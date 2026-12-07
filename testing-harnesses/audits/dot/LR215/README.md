# LR215: transfer WideCDC's overlapping-word idea to frozen Gear controls

Read [WideCDC, FAST 2027 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-udayashankar.pdf), particularly overlapping extrema and gated SIMD in §4, [VectorCDC, TOS 2026](https://cs.uwaterloo.ca/~alkiswan/papers/VectorCDC_TOS_2026.pdf), and [sequence-based chunking, TPDS 2026](https://sreeharshau.github.io/papers/VectorizedSeq_TPDS26.pdf). This is a portable scalar WRAM experiment, not a port of the SIMD algorithms or a reproduction of their throughput. A disjoint-word ablation tests what happens when overlapping candidates are missed.

Use the native frozen Gear cutter, byte extrema, and 2/4/8-byte extrema; retain native min/max chunk caps. Run fixed-window controls and separately choose the prefix window from one independent uniform input to approximate Gear's 67,650 B training mean. None of the four evaluation families tune the window. Verify byte coverage, hash unique chunks, and charge native payload price plus 44 B per record. This is not a live physical pack; it excludes index, rewrite and remote-read costs.

| Held-out family | Frozen Gear | Best within calibrated overlapping sweep (descriptive only) |
|---|---:|---:|
| Random insertion | 4,685,056 B | 4,586,440 B / 2-byte |
| Sparse-valued records | 624,143 B | 653,356 B / 1-byte |
| Tar with controlled edits | 9,614 B | 7,777 B / 1-byte |
| Three tracked-source overlay revisions | 2,107,822 B | 2,086,329 B / 4-byte |

The 4-byte source result is only ~1% smaller and moves p95 chunk size from 213,775 B to the 262,144 B cap. The tar gain does not require wide words on this data. Disjoint scanning particularly hurt the real source versions; e.g. fixed-window 8-byte overlap 2,140,279 B versus disjoint 3,633,029 B. Chunking times are diagnostic and timing noise is visible. No default or format change. A subsequent qualified effort should test large artifact families and separate native bounded-range cost from chunker speed.

Reproduce with MA422 on the closed DF48 overlay, native GF2 fixtures and the included test. Set LR215_GOSOURCES to colon-separated outputs of the recorded exact MA356, MA395 and MA422 reconstruction steps and run go test -run '^TestLR215WideCDC$' -v.
