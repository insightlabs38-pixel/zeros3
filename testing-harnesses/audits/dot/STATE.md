# ZeroS3 Dot research state

- MA56 ACTIVE, owner `8aa06e83a707fb4850d45c19ba9de7b4`, lease through 2026-12-05T11:41:53Z.
- MA55 closed at db6cf4ab91a4c62e2bb5a2051491889e435ad84b. Freeze closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43; DF40 remains active.
- Scope: authority CLI/memory controls, persistent optimizer read-cost keys, exact cache serialization and adjacent memo shape. See MA56/PLAN.md.

- First exactness checkpoint: stock and combined prototype match all key, file, memory-floor and native optimizer receipts. The native restart reused 18 persisted read costs and selected the same five changes. Independent benchmark lanes are running.

- Independently reproduced and fixed GOGC=off lifting the offline soft limit and positive MiB overflow. Stock failed only the affected controls; each isolated fix passed its lane. The store close/reopen and extended exact cache controls now pass on stock. Next: 3x-cap exact prefix, a genuinely nonescaping key buffer, and five matched selected pairs.

- 393,216-row canonical cutoff: exact prefix across 8 stress controls. Five paired timings beat both stock and split-only sorting for naturally distributed keys, not uniformly on contrived first-byte ties. Current frontier: bounded stack key and exact key-slice capacity cohorts; all accepted mechanisms still require selected composition and race.
