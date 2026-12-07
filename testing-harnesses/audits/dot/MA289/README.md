# MA289: decoding is not proof of byte-identical replacement

**NEGATIVE_WITH_EVIDENCE.** A follow-up to DF47's suggestion for reducing the existing recompress-and-keep proof. Ordinary decoded SHA plus the same compression codec is enough to verify a pack's payload semantics, not to certify that current recompression would write exactly those bytes. A faster proof cannot silently change that contract or make the existing recompress flag a no-op for older payloads.

Build nine packs using native staging: three data families, each in current encoding, a different valid DEFLATE encoding for all 160 records, and a different valid encoding only for the last physical record. Alternatives all decode to exactly the same logical bytes and digest, keep the same codec, and beat the current minimum compression threshold. Decode-only accepts all nine packs; the exact current proof accepts only the three matching packs and rejects the same-codec alternatives, including the last-record case.

| Pack geometry | Exact proof records visited | Decode-only records visited | Decode-only/stock, three families |
|---|---:|---:|---:|
| Byte-identical | 160 | 160 | .213–.346× |
| First member differs | 1 | 160 | 8.237–9.591× |
| Last member differs | 160 | 160 | .205–.268× |

Seven same-round repeats and stock A/A are retained; these are local proof costs and not a full replacement throughput claim. Do not adopt the tempting decode-only shortcut. Any future proof needs explicit, trustworthy identity of the encoder/coder version, its configuration and the source-byte representation, or it must still compare the canonical encoding. A header's codec identifier is not enough. [Reproduction](REPRODUCE.md).
