A-only exact harness checkpoint, closed DF40 plus LR50 and MA84 composition. Separate stream/range/metadata interventions each reproduced seven whole-output digests and 406 requested ranges with identical component-read call/byte counts. Widths 1, 2, 4, 8, 18, 144 and 4096 include unaligned requests, shortened last chunks, copy and residual operations, derived bases and stored extent data from two public files.

- Stream reuse on public GGUF: 2.38 MB allocated per 1.18 MB input becomes 262 KB (width 1) or 525 KB (width 2+); the pre-XOR original SHA is unchanged.
- Into-slice point reads, 49,153 bytes requested, width 2: 418,688→103,680 B/op, 0.64× paired time, same source work. Native verification and charge-ledger comparisons underway.
- Validating a deliberately large 14,000-operation recipe without retaining names or operations for reachability uses about 48 B/op instead of 3.20 MB. This is a stress fixture, not a typical model under the assembler limit.
- ONNX layout exactness preliminary positive on public BERT; the pre-existing legacy MNIST rejection is a negative control, not new support. Retained layout is still being qualified alongside actual native S3 roundtrips.
