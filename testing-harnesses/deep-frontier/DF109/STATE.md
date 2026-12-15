# DF109 state

DF109_READY (odd integrator and sole publisher; DF108 even contributor, DF108_READY a0117097d).

- Owner token: df109-27a6d8ea5c48 (held for integration).
- Baseline: research/next 4064266c79cff4e8998e370d24894d95fe975aaa (DF106_COMPLETE DF107_COMPLETE DF106_DF107_INTEGRATED).
- Candidate: engine 61830ea8c (research/df109; generated sections current). Commits after it change only DF109 report files.
- Lease: active, expires 2026-12-15T18:12:25Z (UTC).
- Interface changes: kind-15 table v2 and recipe version byte (store feature exepcln, transfer-negotiated);
  private rgNode.exeNorm, rgGraph.exeNorm, rgCandSet.pairedWith; authRepBody.readSeek serves kind 15.
  Generated: source map, rgProducerSource (regenerate after merging DF108). No overlap with DF108 interfaces.
- Remaining work: gates on research/df108-109-integration c6240416f (merge 10ed24cf8 + lab-only corpus test move); publish; close both.
  validate.sh fast and authority once; publish to research/next; close both.
