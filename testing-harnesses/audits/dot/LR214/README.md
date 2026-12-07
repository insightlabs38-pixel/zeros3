# LR214: compact contiguous DEFLATE translation directories

[The Price of Random Access, September 2026 preprint](https://arxiv.org/abs/2609.16731) shows why seek tables must be included in archive pricing. [RASK, FAST 2026](https://www.usenix.org/system/files/fast26-zhao.pdf) motivates directly representing ranges and grouping nonuniform mappings; its cloud block-store protocol does not transfer. [Bellomo et al., SEA 2025](https://doi.org/10.4230/LIPIcs.SEA.2025.5) found that succinct indexing can cost lookup time versus optimized integer search. Our contiguous replay grid already has its needed order, so this experiment tests wire redundancy rather than adding a learned or succinct lookup index. [RubikFS, FAST 2026](https://www.usenix.org/system/files/fast26-huang.pdf) offers a separate physical grouping comparison; it changes payload locality, while this experiment holds each component and its location fixed.

Replace compressed JSON frame rows with binary lengths and a flag; compare explicit starts and hashes, implicit contiguous starts, and implicit starts with program/source digests bound by the existing ordered member table. All three retain the explicit output SHA and still use native DEFLATE directory validation and replay. This is an in-test preview, not a compatible recipe or an engine patch.

| Cohort | Native recipe | Contiguous/hashes | Contiguous/member ordinals |
|---|---:|---:|---:|
| Actual gzip, 2,049 raw frames | 90,519 B | 46,989 B | 35,402 B |
| Matched-level token-copy, one edit, 8 translated frames | 4,294 B | see native log | 2,307 B |
| Matched-level relative, one edit, 7 translated frames | 4,183 B | see native log | 2,233 B |

Fifteen native compiler cohorts, three encodings each; all recreated the same native index fields and verified one whole replay and 16 ranges per cell. Missing ordinals and truncation were rejected. Four mode names on the different-level control mostly reduced to raw frames; the separate same-level controls ensured both translated metadata and real edited output were verified. The 55,117 B headline is recipe-only, about 4.1% of the gzip object's bytes on the flush-heavy control before counting member records; real net storage requires pricing packed objects against competing authority representations and unchanged reachability. The current design is not selected. Next: replace large metadata header vectors independently, then qualify format refusal and replication only if held-out physical savings justify them.

Apply selected MA428 and MA429 on DF48. Copy code/lr214_translate_wire_test.go and MA428's fixture into the normal native engine test package. Run go test -run '^TestLR214NativeRecipeDirectory$' -v with existing GF2 fixtures.
