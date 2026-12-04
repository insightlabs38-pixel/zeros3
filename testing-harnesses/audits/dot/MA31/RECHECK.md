# Recheck inherited coverage at DF37

The current engine is not inferred from a moving branch head. The DF37 close `c5cf66933a2fe5d91ee61dd2839c48dab946fd47` reports a strict root-suite pass on `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356`. The closure and tested commit have identical zeros3.go bytes. The DF37 partial verdict is a holdout storage gate, not missing engine qualification.

`raw/revision-delta.tsv` compares the DF33 and DF37 engines with Go AST declarations keyed by function/receiver or declaration identity, ignoring line-only movement. `raw/reviewed-impact.tsv` also resolves each last-reviewed MA range against its **own** historical immutable source, then compares fully covered declaration bytes to DF37. It identifies actual changed/missing declarations; additions with no previous covered identity are listed separately in the revision delta. Historical ranges stay unchanged.

Rechecked near this audit: `storeRepSource.chunk` uses repChunkLength on both remembered and prefetched data; `storeRepSource.prefetchEnts` charges the byte delta on replacement. Both are present in the qualified pin and are the intended fixes for MA30-001/002. Remaining nearby source contracts for the Merkle path were read for this audit, not claimed as wholesale requalification of MA30. Static scope for those two changes is supported by DF36’s explicit integration receipts.

Highest-priority older changed scopes are the new segment rotation, maintenance gate/runner and pack compression declarations. Those need targeted follow-up, not an artificial restart at line 1. No claim that any new behavior there fails was made here. Preserve older source checksums alongside the new stale rows.
