# MA1144: cold descriptor parser pass count

Extract the exact closed DF67/68 CDC and descriptor helper implementations. On actual file-derived valid shape arrays, compare the incumbent decoder with canonical-width check using integer bit length and then the fused checked length/offset-building loop. Preserve full digest rows, every offset, object length, wire bytes and bytes-consumed. One intentionally wide synthetic fixture probes the 8,192-reference shape from MA1142. Seven shuffled repetitions, identical compiler, single Go runtime, no parallel native timings.

Advance only if a candidate shows a repeatable valid-input win on real-shaped data across multiple shapes and on packed signed cold-root reads. A standalone version should keep the incumbent size and ref-count bounds, canonical length, length checks and error behavior, and pass strict producer identity. Width-only and fused accounting are independent changes; do not infer either from MA1143's file-read allocation result.
