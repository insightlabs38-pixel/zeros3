# LR700: Measure tiering per stage; keep snapshot state out of a generic memo
The FAST '27 [ByteTier preprint](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-huang.pdf)
uses separate storage pools, deferred capacity writes and workload-aware
aggregation. Its performance numbers are not a ZeroS3 baseline. The usable
idea is accounting for foreground and background costs separately, with
grouping selected after layout constraints are known. ZeroS3 already batches
some cold uploads and cannot publish stubs based on an origin acknowledgement
alone. Do not borrow an acknowledgement or erasure-code policy.

- MA2241 priced actual applied cold objects: changing only the singleton
  eligibility from 2 to 4 MiB cut zstd logical local reads by 75% and curl by
  56%; verified origin payloads and restored history stayed identical. MA2247
  held the same positive controls with a real separate origin process. This
  motivates qualifying a bounded singleton change, not increasing batch
  sizes across all operations. MA2243/46 distinguished scratch inside the
  builder from whole-offload allocations: the isolated reduction did not
  imply a proportional endpoint-level saving.
- FAST '27 [CakeMask](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-yan.pdf),
  Figure 2 and sections 3.1–3.3, merges durable ordinal-addressed base masks
  with recent sequence-stamped deletion marks. There is no direct analogy
  between a row deletion and offload-pack liveness: two aliases, retained
  versions and snapshots can keep the same digest live; multipart and
  dependencies contribute roots too. A cross-pass visibility memo would
  require a pinned locator and authoritative generation/root identities plus
  safe invalidation through prune, restore, and rollover. MA2242's per-manifest
  batching did not reduce the number of persisted rows read. Neither
  bitmap persistence nor cross-pass memoization is selected.
- A concrete future screen is dense pack ordinals for an exact, per-pass
  shortlist, paired against sparse lookup at fixed pinned liveness. Qualify a
  higher-reuse rule only if it avoids actual rows/probes on persisted high
  churn, keeps sparse unique controls flat, and preserves history/metadata
  exclusions under reopen. Existing LR25 prefix filtering and MA2226 positive
  memoizations are baselines rather than proposed changes.
