# DF90 state

- Owner token: df90-b180fd9dbcc4 (recovery owner; took over abandoned df90-685c1045639b after its unrenewed expiry 07:34:27Z).
- Role: DF90 contributor (portable full and differential bundle processing). Integrator: DF89 (research/df89-90-integration).
- Baseline: research/next 7359d680a003548b6d5b30f6fac89a08353f1946 (DF88_COMPLETE).
- Lease: released.
- Status: DF90_COMPLETE (integrated by DF89 on research/df89-90-integration, tested tree f040c7f5962aef5a05f2280683e1dc023d55b792; receipts in DF89/raw/integration-*). Was DF90_READY. Candidate 7bc7a8e9e0e25e7d5abf4e78958f5c2e7fc42b17 (zeros3.go blob 05baf328; source map 55/55, test map 40/40, producer source regenerated, producer sums unchanged). Later commits touch only DF90 docs/evidence/STATE. See README.md.
- Integrator notes: zeros3.go bundle section only (export workers, packImportSink gated on the compressed-pack level, inline manifest records with spill, proof workers, reader pipeline); readSnapshotFrame/portable frame bytes unchanged. Regenerate source map and rgProducerSource on the combined source.
- Remaining: none.
