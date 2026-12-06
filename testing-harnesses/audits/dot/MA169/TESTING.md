# Qualification

- Exact patch reapplication gives preview SHA-256
  52b7ed9ca98d867bbb1da6cacfc861cd3316ffecf0c46669733703fbe0a7ec7f.
- Native and race both passed nine top-level targets, including
  six concurrent part/abort replay trials, two same-part replay/rollback
  scenarios, signed complete/GET/pagination, and existing J2 replay,
  damage refusal, golden, sync fault and multipart controls.
- Explicit 20 small rows split 16/4; after a serial fence five longer
  authenticated recipes split 2/2/1. Opening a shared view recovered
  all 26 acknowledged part numbers and the exact final ETag.
- Failed grouped sync returned the injected EIO to both valid callers,
  preserved the invalid upload's distinct error and the prior log
  byte-for-byte, poisoned writes, and reopened with the old part.
- Standalone Go 1.27 build and vet passed. No full repository suite,
  power-loss test, real remote/volume configuration, or over-the-network
  throughput benchmark was run.
