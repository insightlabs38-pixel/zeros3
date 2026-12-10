# Exact numeric/ZN7 audit handoff

Use [MA1069](MA1069/RESULT.md) for the combined same-format overlay on integrated DF65/66 097a411a83bf7e7a323ddc16d3c9f05e929b0b40. Optionally use the individual, independently qualified patches instead. Audit branch only; not merged.

- [MA1056](MA1056/RESULT.md): exact constant-codebook IQ4 interval lookup, roughly 0.56–0.58× for typical wide rows. Preserve legacy arithmetic/ties.
- [MA1057](MA1057/RESULT.md): one exact histogram traversal, no context vector, direct decode table. [MA1059](MA1059/RESULT.md) shows actual whole later Pythia encode 417→324 ms at wide windows with the same 17,713,593-byte container.
- [MA1060](MA1060/RESULT.md), [MA1065](MA1065/RESULT.md): cheap exact narrow rejection and small-sample scoring, plus byte-aligned FPE packing. Larger scoring and unaligned F16 stay unchanged.
- [MA1066](MA1066/RESULT.md): read-only identity view and direct residual output. Later F16 containers used ~85 MB less transient allocation in the independent whole-file screen; packet bytes unchanged.
- [MA1067](MA1067/RESULT.md) is a separate bounded prepared-plan option. [MA1068](MA1068/RESULT.md) checks analogous windowed reuse including physical piece identities. Neither is included in MA1069.
- Negative: [LR403](LR403/RESULT.md), [LR404](LR404/RESULT.md) and [LR405](LR405/RESULT.md) did not justify adding a prefix/frozen-book format. Current NRC already models the ordered residual and reference exponent. These results are from actual pinned F16 checkpoint pairs, not a broad claim across model architectures.
