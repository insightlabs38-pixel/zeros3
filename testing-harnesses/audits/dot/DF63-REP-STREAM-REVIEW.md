# DF63 representation stream ownership checkpoint
- [MA851 standalone capacity sizing](MA851/RESULT.md) applies to pristine DF63. It is the already-studied LR20 size hint, not a new proof policy or slab-reuse proposal.
- [MA843](MA843/RESULT.md) is the separate Git compressed-piece copy patch, including MA829/833/838. No runtime Git sparse path is in either patch. [MA850](MA850/RESULT.md) validates range sizing under the private Git oracle and preserves the cold/mixed vs one-hot split.
- To compose MA851 and MA843, merge the substantive exact diffs and regenerate the whole-engine stamp once. Do not combine the two stamps verbatim or assume elapsed times add. Repeat reader/producer qualification on the composed file.

- **Preferred independent patch:** [MA854 short-only](MA854/RESULT.md). [MA852](MA852/RESULT.md) demonstrated 80–81% less allocation on signed 4 KiB SQLite/CARv2; whole hints were not retained in the preferred patch.
