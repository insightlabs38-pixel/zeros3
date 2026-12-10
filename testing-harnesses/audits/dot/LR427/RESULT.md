# LR427: measure digest-dictionary limits before proposing root encoding

[FAST 2026 CloudTS](https://www.usenix.org/system/files/fast26-zhang-kai.pdf) uses dictionary/partition separation for repeated tags; [FAST 2025 GogetaFS](https://www.usenix.org/system/files/fast25-pan.pdf) evaluates different merged mappings for deduplication metadata and explicitly prices the added mapping layer. Neither implements this proposal. The question here is narrower: would replacing repeated full chunk identities by short IDs justify a new parsed root layout?

Extracted aligned Gear CDC and reproduced exact ordered (SHA-256, length) rows from six file-derived arrays. The favorable payload bound counts full 32-byte distinct digests plus fixed 4-byte length and the minimum whole-byte slot per row. No map, allocation, offsets, parser, cache lookup, ownership, file format or RSS claims. Same-engine source revisions and their compressed archives are correlated; the two generated SSTs differ in codec.

- **Within one descriptor:** all six had 100% distinct identities (54, 54, 1,124, 1,158, 56, 28). Any local digest dictionary adds bytes even before its header.
- **One global dictionary:** 2,415 distinct identities over 2,474 rows. Best-case payload **92,124 B vs 89,064 B** direct (+3.4%). 12 recurring identities across the compressed archives did not rescue it.
- **Sibling-only upper bound:** two raw engine revisions shared 47 of 54 identities. A hypothetical dictionary scoped only to those siblings could occupy 2,492 B vs 3,888 B direct (−36% ideal). This is a possible immutable ownership optimization for verified sibling roots, not a reason to put every root into one global dictionary.

Hold format/layout changes. Future sibling experiment must show the same descriptor construction is actually reused in a live signed root-cache trace, then include lookup, memory ownership and pruning costs.
