# DF131 state

- Status: DF131 active. Integrator/publisher of group DF128/DF129/DF130/DF131.
- Owner token: df131-c5037c1439f3. Lease to 2026-12-22T15:03:17Z, renewed before expiry.
- Baseline pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126_COMPLETE DF127_COMPLETE DF126_DF127_INTEGRATED,
  both leases released), engine blob ca0edac998909567477b4650ad6cd5f43342c2dd. No recovery needed.
- Checkpoint: DF131's own engine frozen (blob 0ef83b9ae6792bcc1154a0f5e381f3ca313906aa) before the second held-out set.
  Done: programs lowered once into xdProg (all readers); ranges from 128 KiB of deltas run in windows (block-sparse pins, long
  uncoded frames in place); a long read keeps base programs from authLongBudget; the window cache covers every replayed body in
  the graph and ZN7, is on by default (32 MiB), decodes neighbouring windows in one call and is dropped at purge points.
  Focused suites: 469 pass, 0 fail in each mode; TestAuth* pass; race clean on the changed paths. Held-out runs done (README.md).
- Tools: code/ (lab tests, ab.sh). Stores were built by the baseline engine; both engines read the same store.
- Integration: DF130 (67ded646, READY) reviewed and merged at 95dcdef0; DF128 (READY) at eaada496. DF129
  not READY yet (active lease); its merge conflicts only in the generated sections and in rgGraph.comp (keep both sides).
- Remaining: integrate DF129 when READY; regenerate source map (testing-harnesses/z4/c1/srcmap.py) and producer sums
  (ZEROS3_PRODUCER_UPDATE=1, TestDF45ProducerIdentity); focused interaction tests; one fast gate, one authority gate; publish to research/next.
