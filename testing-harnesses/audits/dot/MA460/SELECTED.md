# MA460: selected on the native DF49 composition
The reusable per-block verifier applies directly after MA455+MA459. Result SHA-256 `f7457e63858b14944bea2dc6f0009405c4c3f916b2a15fd878e0ab8d0acaa620`. All eight model unit and checkpoint/skeleton hashes still match the isolated stock results; the byte-for-byte replay checks and whole/sparse codecs remain exact. This preserves verification, not just decompression output.

- Normal focused suite: ten top-level tests in 154.324s; all eight canonical reach fixtures, sequential/parallel codec seek, feature gating, structured bounds, default producer identity, and the three audit tests.
- Race detector: test-only bounded repeat run retains five native restart fixtures, eight actual literal/sequence replays, eight model cases, and ordinary parallel predefined reads. The three long reach cases run in the normal full focused suite. See raw/audit-race-scope.patch; it is not a selected source or test change. The preceding MA455+MA459 composition independently passed all eight under race.
- Vet and a one-file standard-library build pass. [Earlier allocation A/B](README.md) is exact but unchanged; no added service timing claim.

This is an audit-only overlay. Apply it in the documented order with [the chain](../reproduce/DF49_CHAIN.tsv); the release and development branches are unchanged.
