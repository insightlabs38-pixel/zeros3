# DF136 state

- Status: ACTIVE. Contributor slot 1 of group DF136/DF137/DF138/DF139. DF139 integrates, qualifies and publishes.
- Owner token: df136-83be0c0d7528. Lease renewed 2026-12-22T21:06:47Z, expires 2026-12-23T00:06:47Z.
- Baseline pin: research/next 6a8f18084021014b79f5b379c56c77554baa746e (DF132_COMPLETE DF133_COMPLETE DF134_COMPLETE DF135_COMPLETE
  DF132_DF133_DF134_DF135_INTEGRATED, all four leases released), engine blob 09f279f0e8ef237400e423185b922abaf96ff9e2. No recovery was needed.
- Direction: an edited declared source is stored as an ordinary windowed delta over the detached source (kind 20). The client finds the residual
  with the engine's matcher, seeded on the source's own diagonal; the server only bounds, proves, prices and publishes. No new format or feature.
- Development set: code/devset.py. Held-out set: code/heldset.py, written before the engine code and not run before the freeze.
- Remaining: engine path, API and CLI; tests (life cycle, refusal, crash, race, transfer); development measurements; freeze; held-out; report.
