# Primary evidence

- [ZipLLM, NSDI 2026](https://www.usenix.org/system/files/nsdi26-wang-zirui.pdf),
  §§3–4: aligned bitwise deltas exploit lineage in model tensors.
  Source tar offsets drift; directly measure fixed and end-aligned copies
  rather than assuming the same alignment benefit.
- [TensorDex, SOSP 2026](https://arxiv.org/pdf/2604.17104),
  §§3–4: compact fingerprints are a way to shortlist reference data
  without treating them as proof. Hold the candidate selection constant
  while varying address-index density and encoding cost.
- [The Design of Fast Delta Encoding, ACM TOS 2024](https://doi.org/10.1145/3664817):
  sampled word indexing is an established way to trade index price for
  fewer match anchors. Here the existing ZeroS3 roller has an exposed
  sampling floor; test multiple densities on the actual wire objective.
- [AITurbo, FAST 2026](https://www.usenix.org/system/files/fast26-hao.pdf):
  calls out the interaction of grouped I/O with end-to-end throughput.
  Our trial phase excludes I/O; a native exporter ablation is required.
