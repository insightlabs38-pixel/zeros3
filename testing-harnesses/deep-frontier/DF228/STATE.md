# DF228 state

- Status: ACTIVE. Contributor slot 1 of group DF228-DF231; DF231 integrates, qualifies and publishes.
- Owner token: df228-80319b0901e6. Lease until 2026-12-27T12:46:07Z (claimed 2026-12-27T09:17:58Z, renewed 2026-12-27T10:46:07Z).
- Baseline pin: research/next b6d507fdf0a1e8ef82d2e7e3de214e8a8badee58 (DF224_COMPLETE DF225_COMPLETE DF226_COMPLETE DF227_COMPLETE
  DF224_DF225_DF226_DF227_INTEGRATED, all leases released), engine blob e53ae50caa87e9a1232c86e26fa788751562dcb4 (source 4c1aa793).
  Gates there (DF227 raw/gate.txt): fast PASS 296 s, authority PASS 1221 s on 4c1aa793.
- Predecessor slot DF224: READY caadbcf1, released, integrated in the pin. No recovery needed.
- Selected (adaptive protocol; alternatives compared in README): a quorum-confirmed register of committed generations over a
  fixed membership. CASPaxos-style single register per name (prepare/accept with ballots, majority, fsynced acceptor state in
  each member store, no log), new section 16zl2, `POST /_zeros3/v1/decision`, `zeros3 decide`, Go `DecisionClient`.
  Value: writer store, epoch, committed roots (kind, id, generation, commitment). take = new writer at epoch+1 only if it holds
  every committed root (pool `look`); commit = only the current writer at its epoch. Not chosen: Raft log of the journal (duplicate
  logging, premature), more single-home If-Match (exists: DF180/DF183, no failover).
  Invariant: an acknowledged change is in every later value; versions form one chain; a stale writer's commit never succeeds.
  Handoff seam: DF229 decides availability (who holds verified copies) before commit/take; DF230 followers serve the register's
  committed generation (`decide read`, DecisionClient.Read); DF231 composes.
- Supplementary, in order after the register: active sessions/mounts in root transactions (16zx), versioned buckets in
  object transactions (16zq), J2 and root transactions (investigate; fix if contained).
- Remaining: all implementation, tests, measurements, report.
