# LR178: How much native LZRC work does a distance optimization touch?

**Measured; no format change.** Instrument the original binary decoder,
with actual independently encoded blocks. Full output bytes and final
probability model match the uninstrumented decoder in all nine cohorts.

| Native block | Direct bits | Forward/reverse adaptive bits | Literal bits |
|---|---:|---:|---:|
| Zeros | 0 | 3,848 | 8 |
| Random | 0 | 105 | 1,044,768 |
| Engine code | 63,251 | 185,354 | 71,984 |
| Go compiler binary | 40,353 | 151,491 | 188,184 |
| Go runtime source | 70,816 | 196,804 | 53,248 |
| Parquet sample | 15,366 | 57,516 | 680,768 |
| SST sample | 32,392 | 95,425 | 149,864 |
| Long-distance copy from prior dictionary | 1,743 | 3,474 | 0 |

These counts exclude selector bits. They characterize occurrence, not CPU
fractions: adaptive updates, direct arithmetic, literal branches and
match copies have different costs. The variation explains why an isolated
primitive benchmark does not establish storage-level speed.

- [Strutz and Rischke, Nov. 2026 v2](https://arxiv.org/pdf/2601.06120v2)
  separate interval arithmetic, symbol lookup and adaptation; their faster
  multi-symbol scheme is a different stream, not a wire-compatible decoder.
- [Shavidze, July 2026](https://arxiv.org/pdf/2607.18541) evaluates
  match granularity and far-offset encode thresholds on a GPU; match
  timing excludes entropy and transfer. Use it as a hypothesis, not a CPU proxy.
- [Adams et al., Oct. 2026](https://arxiv.org/pdf/2610.17586) separate
  entropy work from upstream inference and change stream parallelism.
  A ZeroS3 variant would need identity, restart and range-read economics.
- [Ribeiro et al., 2026](https://arxiv.org/pdf/2606.17712) evaluate
  ratio, encode/decode and Pareto tradeoffs under bounded memory and decoder
  size. Preserve these distinctions in a future encode-side study.

Next: reduce wasted native distance pricing without changing chosen
edges, before testing any lossy-to-compression but lossless-to-content
match filtering. Quote ratio, encode and decode behavior separately.
