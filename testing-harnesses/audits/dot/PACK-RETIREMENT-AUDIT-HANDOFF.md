# Online pack retirement audit

Pinned source: `690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd`.
These artifacts preserve actual retirement membership, the existing
generation bitmap, lock order, and old-reader behavior. No change to
pack layout or liveness rules; no full-maintenance throughput claim.
The pinned online default selects at most eight source packs. The
128-target benchmarks are stress controls, not default-size passes.

- [LR805](lr805/README.md) separates pack visibility from the cost of
  finding pack ordinals under the swap locks.
- [MA2826](ma2826/README.md): hashing is useful at high target counts,
  but slower at low counts. Not a blanket replacement.
- [MA2828](ma2828/README.md): one tier-local list scan improves the
  middle; keep the direct path for tiny plans. [MA2830](ma2830/README.md)
  qualifies the tier-local candidate without bundling high-count hashing.
- [MA2829](ma2829/README.md): independent no-op snapshot issue.
  An empty or cancelled retirement must not look like a dirty generation.
  [MA2831](ma2831/README.md) qualifies the independent guard.
- [MA2832](ma2832/README.md): measured the reload-side inventory
  scan when no retirement can be hidden. Do not infer reload latency
  from a preflight-only result.

[MA2833](ma2833/PLAN.md) measures that preflight separately in real
inventory reload, verifies every pack file identity, and compares
signed reads after reopening.

[MA2834](ma2834/README.md) is the combined source-stamped online artifact.
It composes MA2830/31 without including the reload experiment.
