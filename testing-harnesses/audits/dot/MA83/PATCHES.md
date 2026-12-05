# Patch manifest

Source lineage: closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b. All diffs target zeros3.go and introduce no new dependency or archive data. The recommended gated integration patch is against the qualified MA82 source, not unmodified DF40.

- selected-after-ma82.patch: gated sliding linked replay, pure append of unchanged frame recipes, and lazy codec-specific dictionary setup. Apply MA82 first. The clean composition after MA80, MA81 (which includes LR48 pruning), and LR49 was verified.
- window-gated-after-ma82.patch: linked replay mechanism only after MA82. window-after-ma82.patch is the broader precursor; measured but not selected.
- emit.patch and cold.patch are independently usable, against unmodified closed DF40. Don't reapply them after the combined patch.
- price.patch is a technically exact but negative alternative. It prices reconstructable profiles and allocates output once, but none of the tested authentic or mixed frames shrank.

SHA-256:
439d8d2a07bfe98dbe892621705586cc1dee2d21199687d7514ac08f097c1be4  patches/cold.patch
72d9a5f22ac7837c2871c038ca26d2cbaa2e54c944d305cd626248cf00d44827  patches/emit.patch
fee3e0928cd24e3857e05f70b78dd093f5030cb7fcf0f545d469f0b3c02e1aec  patches/price.patch
bad898abe6221eebef9365fc89ff422f489a47cebad1bd883996f99765602709  patches/selected-after-ma82.patch
54592db292c25f5e086929ea20f2d5b4a6a006def9313a7b7340209bf97a7d76  patches/window-after-ma82.patch
24a5555bfea4b38796b664901435a338a10b8176a2e409a1b5bf103f45bd2980  patches/window-gated-after-ma82.patch
