# Ordinary lane only: exact plans without unused cohort classification

A real reopened store had 384 current keys, 128 more retained roots, and 26 eligible cold packs; live metadata was not offloaded. All five scopes passed 5 rounds against two controls, preserving the entire ordered effective plan before hold and caps and at selection, along with report and eventual data reads. This was an actual engine dry-run, not a remote apply or billing test.

- Online hold with cap: 512→0 discarded lookups, 3 packs selected / 2 held / 21 pending unchanged. Nonnil no-op allocated 1.840→1.760 MB (5/5), normal wall median 2.436→2.054 ms (4/5 against both stock controls).
- Online hold without cap: 22 selected / 4 held unchanged; nonnil no-op 1.854→1.773 MB (5/5), normal wall 2.462→2.262 ms. Hold disabled and ordinary offline cohort controls still did all 512 lookups.
- Nil observation had a larger allocation improvement but changes root ordering and authority refolding; keep it separate from any proposed safe guard.

The ordinary executable and phase receipts match. The stage is explicitly incomplete: initial race final output copy hit ENOSPC before running any race test. Reuse this checked ordinary work and retry only the missing executable; then verify independent apply/readback before any runtime claim.
