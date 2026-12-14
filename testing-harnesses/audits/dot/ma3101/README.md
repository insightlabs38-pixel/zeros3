# MA3101 · Reuse typed digests in live archival planning

All 46,250 members matched stock results, sequence-relative history and
reopened bodies. Using the already-known digest and existing scoped
key saved about 5–6% cumulative allocation on long-key histories,
under 1% on short distinct keys, and nothing on fresh inserts. On top
of lean bookkeeping, reusing the pending key as well saved another
3–4% on long-key cases. Timing did not reliably beat the identical
control. Hold a production change until a representative workload
shows enough benefit. Replay and the on-disk encoder still use their
existing checked paths.
