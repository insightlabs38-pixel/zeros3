# ZeroS3 Dot research state

- Status: READY MA22; LR12 warm basis promising, stateless threshold unmet.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 923d85ad260e35c603cdb0a66255267dc7682605 (DF32 tested); close: 195bb29bddad93460d34be24b7adeec53f66a140. Same engine at close.
- Upstream DF33 heartbeat 2752609 is active and has the same tree as DF32 close; do not treat it as a qualified source pin.
- Lease: none. MA22 must recheck the latest explicitly closed upstream and Duet before claiming the exact slice.
- Last completed: LR12. Seven full PDFs and signed tests isolated exact warm-roster savings. No protocol default changed.
- Next: MA22 DF32 lines 42155–44109 if pin unchanged. Review all root membership, sync negotiation/commit, transport and local-file scan paths.
- Publish only to audit/dot by connector; verify exact author and committer and expected-parent non-force fast-forward.
