# MA378: Verify paged snapshot identity without returning a flat frame

Logical snapshot readers and ordinary catalog enumeration need decoded rows, not a saved portable buffer. Keep the complete page traversal, SHA checks, ordering, bounds, reported page identities, and exact portable SHA check. Use the existing canonical snapshot proof writer to produce the same digest without a full output copy. Explicit frame consumers still materialize exactly the previous bytes; namespace projector routes not using this reader are unchanged.

Two paired native runs at 32,768 entries remove 8.27 MB of cumulative allocations on both stat/read and enumeration (roughly 75.11→66.84 MB and 75.15→66.88 MB). No reliable elapsed improvement; one host outlier is retained. This does not change on-disk page use or all GC paths. The exact portable digest mutation is rejected, the visit set matches, and ordinary frame exports are byte-identical.

Clean patch after MA377 plus native verification/race, page golden, portable compatibility, page sweep and standalone build/vet. The initial golden run lacked copied test data; restoring the two exact files from the closed DF48 checkout resolved it without changing code. The ablation runs after MA372; testdata/fb11 comes from the closed project tree.
