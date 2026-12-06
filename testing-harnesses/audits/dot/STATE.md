# ZeroS3 Dot research state

- MA112 ACTIVE. Owner token: b7a9c4df281843b2895cf700ca45e8df. Heartbeat: 2026-12-06T02:58:32Z Lease: 45 minutes.
- Closed DF42_PARTIAL cc44a306319c09426a898e357ee615a8e99308fa, preferred through MA111, active source 543541a4f4b8bafa16c957352ffc78db0c80fbb74b003f6c0e0bb6f839daa380. DF43 877b6709e8610b7284a85552d9a1351cdce90d13 was an active claim, not closure.
- Scope contiguous CLR context/heap sizing and slot restoration through just before Decode, plus reverse-heap lookup call sites. Exact read/fault, field membership, allocation and per-request measurements planned before choice.
- LR64 was cold/release research only; no engine changes or stack update.
- Publish only audit/dot.
- Exact context/reader and heap proof passed across all separately built variants. Full native wire and CPU/allocation pricing in progress.
