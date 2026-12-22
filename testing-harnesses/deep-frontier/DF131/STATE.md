# DF131 state

- Status: DF128_COMPLETE DF129_COMPLETE DF130_COMPLETE DF131_COMPLETE DF128_DF129_DF130_DF131_INTEGRATED. Published to
  research/next by fast-forward.
- Owner token: df131-c5037c1439f3. Lease released at publication.
- Baseline pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126_COMPLETE DF127_COMPLETE DF126_DF127_INTEGRATED,
  both leases released), engine blob ca0edac998909567477b4650ad6cd5f43342c2dd. No recovery needed.
- Checkpoint: DF131's own engine frozen (blob 0ef83b9ae6792bcc1154a0f5e381f3ca313906aa) before the second held-out set.
  Done: programs lowered once into xdProg (all readers); ranges from 128 KiB of deltas run in windows (block-sparse pins, long
  uncoded frames in place); a long read keeps base programs from authLongBudget; the window cache covers every replayed body in
  the graph and ZN7, is on by default (32 MiB), decodes neighbouring windows in one call and is dropped at purge points.
  Focused suites: 469 pass, 0 fail in each mode; TestAuth* pass; race clean on the changed paths. Held-out runs done (README.md).
- Tools: code/ (lab tests, ab.sh). Stores were built by the baseline engine; both engines read the same store.
- Integration: DF128, DF129 and DF130 (all READY, leases released) reviewed and merged; combined engine frozen, blob ed6336f93d887c5e2a3fd119fdcc7c852a18bba4.
  Source map and producer sums regenerated. Interaction suites 154 pass, 0 fail in each mode.
- Gates on a4ea67b8: fast passed; authority exited 1 (2 failures, 2 unlisted skips), corrected in tests only and checked in a targeted
  way, not repeated (README.md, raw/gate/). The engine is the one the gates ran.
- Nothing pending. Further work: IDEAS.md.
