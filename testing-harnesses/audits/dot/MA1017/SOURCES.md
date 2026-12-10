# Translation considerations and research constraints

- [RFC 8878, treeless literal blocks](https://www.rfc-editor.org/rfc/rfc8878.html): an established format lets blocks share a previous Huffman table, but the ZeroS3 candidate is only an in-request memo of an unchanged verified plan. It creates no cross-block format dependency.
- [The Price of Random Access: Measuring Block Granularity Across Four Compressed Formats](https://arxiv.org/abs/2609.16731): small-range cost depends on which blocks are reconstructed. Here the frame geometry is fixed and the tests measure exact small, edge and wider ranges separately.
- [Tradeoff Between Speed and Memory Requirements for Decoding of Prefix-Free Codes](https://www.mdpi.com/1999-4893/19/1/5): decoder table size is a separate design constraint. This trial bounds how many already-built tables a request may keep; it does not substitute a decoder or extrapolate its published timings.
