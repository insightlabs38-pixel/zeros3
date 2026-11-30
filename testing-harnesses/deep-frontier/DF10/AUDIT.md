# DF10 prior implementation and literature audit

- GF7 translates selected compressed source token runs. GF2 skips
  token processing for compatible encoded spans. DF1 removes
  canonical-varint allocations, fuses writer fields and accelerates
  symbol decode. DF2 retains an oldest compressed basis and packs
  numeric corrections. DF2-SATURATION and DF4 share older replay
  work across requests. The principal experiments use no such
  sharing. [GF7](../../grand-frontier/GF7/README.md) ·
  [DF1](../DF1/README.md) · [DF2](../DF2/README.md) ·
  [DF2-SATURATION](../DF2-SATURATION/README.md) · [DF4](../DF4/README.md)
- DF3 established the strongest native authority and pack planner.
  DF8 and DF9 found that active decision pages mostly held required
  data. The exact compressed-output basis is a poor target for
  another layout pass. [DF3](../DF3/README.md) ·
  [DF8](../DF8/README.md) · [DF9](../DF9/README.md)
- DEFLATE defines canonical code assignment, LSB field ordering
  and Huffman codeword bit order. Nominal equality of tokens does
  not make source and target bits equal. GF7's independent frame
  digest remains an authentication boundary even with exact
  within-frame transition shortcuts. [RFC 1951](https://www.rfc-editor.org/rfc/rfc1951)
- zlib's zran example uses block alignment and an inflated LZ
  dictionary checkpoint to seek the *plain* output of a compressed
  member. ZeroS3's archive runs the inverse operation. Its proven
  seek positions locate compressed output through a predictor
  unit's plaintext and explicit syntax. Predicted dynamic headers
  may need an entire block's tokens. [zran](https://github.com/madler/zlib/blob/v1.3.1/examples/zran.c)
- Preflate reconstructs the original compressed wire by conditioning
  on plaintext and storing prediction corrections. ZeroS3's archive
  likewise conditions on plaintext. The serialized models and
  predictor profiles here remain fixed. Contiguous chronological
  candidate storage changes how their exact old ranked LZ queries
  execute. The representation and adaptive model stay the same.
  [Preflate](https://github.com/deus-libri/preflate)
