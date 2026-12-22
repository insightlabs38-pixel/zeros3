# DF131 state

- Status: DF131 active. Integrator/publisher of group DF128/DF129/DF130/DF131.
- Owner token: df131-c5037c1439f3. Lease to 2026-12-22T14:13:43Z, renewed before expiry.
- Baseline pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126_COMPLETE DF127_COMPLETE DF126_DF127_INTEGRATED,
  both leases released), engine blob ca0edac998909567477b4650ad6cd5f43342c2dd. No recovery needed.
- Checkpoint: DF131's own engine frozen before any held-out measurement, blob 66dcd74c845e6bd8d4d629e54602b045fdedf633.
  Done: programs lowered once into xdProg (all readers); ranges from 128 KiB of deltas run in windows (block-sparse pins, long
  uncoded frames in place); a long read keeps base programs from authLongBudget; the window cache covers every replayed body in
  the graph and ZN7, is on by default (32 MiB), decodes neighbouring windows in one call and is dropped at purge points.
  Focused suites: 469 pass, 0 fail in each mode; TestAuth* pass; race clean on the changed paths.
- Tools: code/ (lab tests, ab.sh). Stores were built by the baseline engine; both engines read the same store.
- Remaining: held-out A/B (hold set, h-tomcat strong), report; then integrate DF130 (READY), DF128 and DF129 when READY,
  regenerate source map and producer sums, one fast gate, one authority gate, publish to research/next.
