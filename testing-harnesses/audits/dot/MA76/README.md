# MA76: avoid repeating work in numeric model planning

**Verdict: EFFECTIVE for planner and streaming work, with no archive-byte change.**

**Baseline:** closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`,
`zeros3.go` 108195–109393, with referenced source/quantizer helpers inspected.
This preserves proposals as patches; engine files and archive format are
unchanged on `audit/dot`.

| Mechanism | Observed result and boundary |
|---|---|
| Reuse predictor and target sample storage; score key residuals in place | Real SmolLM2 mixed-width, eight candidates: 522,730 → 39,272 B/op, 1,164 → 19 allocations; target and base read geometry unchanged. Fused histogram scores match bit-for-bit across 9,216 half, BF16 and FP32 cases. |
| Group exhaustive target reads by identical window geometry | With a mixed aligned/permuted five-base set, SmolLM2 encoded archive target I/O dropped from 1,830,528 to 784,512 requested B (112 → 48 reads); Pythia from 344,064 to 98,304 B (21 → 6 reads). Six exact oracle scores agree in each of six source/window cases. Base reads and record bytes unchanged. Skip the unused checksum only in this dry sizing path. |
| Reuse exact native widening and via-F16 conversion per quantizer candidate | Real BF16 source widened to F32, two candidates and five importance vectors in Q4_0: 4,944,304 → 618,928 B/op and 55 → 11 allocations; CPU stayed near parity in the isolated full-profile lane. |
| Stop scoring a simple producer only when it cannot tie | Force a full scan before a strong incumbent exists, and keep the full-score prior unchanged. Weighted Q4_0 with two authentic-derived bases, five vectors and the correct variant, guarded bound was ~19 ms vs ~200 ms nominal full scan in three paired medians, with spread in the receipt. Submitted producer rows fell from 4,608 to 864; the guaranteed-negative lane submitted all 4,608 in both runs. These are producer search timings, not end-to-end storage improvements. |
| Recycle ordered encoder jobs and input scratch | In 128 stored 32 KiB windows, one-worker B/op fell 24.04 → 19.96 MB (26.0 → 22.2 ms paired median), and four workers 24.04 → 20.16 MB (17.1 → 13.6 ms). Release only after ordered writing; eight ordered archive runs across 1/2/4/8 workers, original writer errors and content hashes remained exact. This is allocator traffic, not resident memory. |
| Preserve legal small sample geometry | Budget 1–127 uses one deterministic centered window instead of unusable spacing; existing practical sample plans stay exact. |

Experiments use independently hashed real Pythia F16 and SmolLM2 BF16
checkpoint slices. Different dtypes, bases and producer weights are
explicit test transformations; the generated quantized targets are
not claimed to be third-party archived quant files. The ten real float
archive hashes, five exact/negative quantized archive hashes, their
chosen plans and exact score values are compared independently.
Reader counts are requested logical bytes, not physical disk traffic.
Advantage is not inferred from compressed byte size (output stays exact).

[Reproduction](REPRO.md) · [Follow-ups](NEXT.md) ·
[Grouped read receipts](raw/equality-guarded.txt) ·
[Bound timings](raw/qbound-medians.tsv) · [Writer timings](raw/writer-ab.txt) · [Qualification](raw/final-exact.txt)
