# DF129 state

- Status: ACTIVE. Contributor slot 2 of group DF128/DF129/DF130/DF131. The integrator DF131 merges, qualifies and publishes.
- Owner token: df129-cd19d943aa95. Lease to 2026-12-22T13:20:58Z, renewed before expiry.
- Baseline pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126_COMPLETE DF127_COMPLETE DF126_DF127_INTEGRATED, lease released),
  engine blob ca0edac998909567477b4650ad6cd5f43342c2dd. No recovery needed.
- Checkpoint: engine frozen, blob cd91b55c4c08877e52d37e1842edf10d6b4149c1, before any held-out store was built. Held-out protocol: lab slide:3, bulk:3, over:3, vdir:3 per family against the baseline engine (bytes, writes, modeled reads); then DF125's s3panel life lane, baseline and candidate interleaved, with first and warm reads on the final stores. Nothing is tuned after it.
- Remaining: affected suites (running), held-out runs, serving A/B, report.
