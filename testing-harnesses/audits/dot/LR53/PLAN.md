# LR53: Exact columnar delta and packed-integer work

1. Read primary full text on lightweight columnar encoding, lane packing, decode-throughput limits, and random access; study the 2026 Velox exact wire-format Delta decoder as an independent implementation.
2. Implement separate native candidates for staged bit extraction and fusion with the existing modulo-32 delta prefix. Measure byte-aligned and arbitrary widths, including actual Parquet producers across families, last mini-block tails and negative minimum deltas. Every decoded byte, consumed byte, layout receipt and failure class must remain comparable.
3. Price whether length materialization and stream framing are more expensive than the bit loop, and prototype a safe bounded storage/allocation improvement if supported. Preserve signed exact read and corpus qualifications. Eliminate speculative general speed claims; compare all widths and producer families.
4. Resume systematic source coverage at MA90.
