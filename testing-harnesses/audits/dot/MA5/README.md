# MA5: packed read and decode audit

**ACTIVE.** Q1 tested source 133703d6d8a8d7c6c6eccf4218b88877ae15ab36. DF32 remains active; its candidate/apply tuning is not substituted for the qualified pin. Source-inspected the complete MA5 declaration span, 8114–10066.

Four independent test lanes: use one descriptor for an uncached local blocked span; reuse temporary LZRC history across covered blocks; accelerate legal short-distance overlapping inflate copies; avoid a record-result heap escape for actual Store.packLookup. Preserve all validation, ownership, selection and format constraints. Existing patches and scripts here are evidence under evaluation, not recommendations. F15 used dictionary-specific preseeded windows; test here is a different use of the general scratch pool and includes dictionary-free spans.
