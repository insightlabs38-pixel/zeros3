- For future heuristic work, test linked repeated patterns and noisy
  prefixes on a broader archived/binary holdout; terminal size alone
  is insufficient without actual encode CPU and real full-pack writes.
- Do not promote the larger long-lived sparse-directory optimization
  beyond exact standalone callers; the selected planning path already
  has all entries and should reuse them, not reopen the file cheaply.
- Next examine the repeated binary digest probes in tierTargets: hex keys
  are already stored in existing manifests, so a compact lookup may save
  query time but can also add decoding CPU and peak memory.
