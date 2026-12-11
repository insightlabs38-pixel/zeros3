# LR462: varint microarchitecture versus actual history decoding

- [SFVInt](https://arxiv.org/pdf/2403.06898) evaluates LEB128 decoding
  with hardware bit manipulation. It makes performance depend on
  instruction support, input-length distribution and surrounding
  code. ZeroS3's first experiment should keep the encoding and
  portable fallback, not add architecture-specific assembly.
- [Go variable-length integer experiments](https://kmcd.dev/posts/variable-length-integers/)
  make a recent primary microbenchmark case for bypassing the general
  loop on single-byte values, and show different behavior when value
  sizes are shuffled. End-to-end history records mix several fields,
  strings, digests, timestamp reads and allocations. Isolated integer
  throughput therefore is not a decoder-throughput result.
- [RASK, FAST 2026](https://www.usenix.org/system/files/fast26-zhao.pdf)
  tackles its block-range index primarily by changing representation
  and leaf materialization. Its range/overwrite model does not directly
  apply to ZeroS3's required retained history. The relevant lesson is
  to compare a smaller decoder tweak against the larger wins already
  captured by [MA1294](../MA1294/RESULT.md) and [MA1297](../MA1297/RESULT.md).

MA1310 uses exact existing wire data and a short unsigned scalar
prefix check, with the old path for all other cases. No encoding or
portability change is implied.
