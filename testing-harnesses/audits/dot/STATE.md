# ZeroS3 Dot research state

- MA43 active. Owner 63e1dd252e6f9463752a6cbc5d539309, heartbeat 2026-12-05T06:25:30Z, lease until 2026-12-05T07:10:30Z. Closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, systematic xdelta scope 78350–80003. DF40 7d19c2c3f77c3999cbb89efd13ae4b765e2c832c active and read-only.
- Last completed LR30 0d7138c4d0dac45ca26e0e584fa729c63cdbdb6a, exact mixed native zstd and four primary sources. MA42 exact Git fixes closed separately.
- Freeze four independent xdelta trial-work controls in MA43/SCOPE.md and code/variants.py before benchmarking; no MA43 patch claimed tested at this checkpoint.
- The full 1,654-line xdelta scope was reviewed. Stock and both initial demotion patches matched 20 complete native envelope reconstructions and every envelope hash, including emitted dictionary and residual modes. The paired screens separately test exact candidate bytes, disabled and no-op demotion, dictionary allocation/state, rare-gram table simplification and ordered windows. Early B/op is sensitive to the standard-library writer pool on short timings; pin warm confirmation before treating noisy byte differences as effects.
