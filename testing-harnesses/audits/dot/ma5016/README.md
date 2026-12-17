# MA5016: qualified locality-only singleton keep

**Verdict:** EFFECTIVE for avoiding byte-identical temporary pack staging
in this scope. No whole-engine CPU, persistent disk savings or default
layout change claimed. Follow-up [fixed-work CPU](../ma5020/PLAN.md) and
[continuation behavior](../ma5022/PLAN.md) are separate.

- Read-only owner f6020da0439d4ae0cfb017bd66b943afba88cefd.
  A single clean producer preserves the exact MA5014 patch and inverse.
- Scope: one fully-live pack clipped from a merge-only group, same pack
  format and tier, ordinary compressed locality output, no explicit
  stage cap or placement. The original keep proof still verifies pack ID
  and the exact re-encoded bytes. Any mismatch takes existing carry and
  publication checks. A kept source cannot remain reserved for retirement.
- In [the actual CLI pilot](../ma5014/RESULTS.md), stock cap one wrote
  20,898 reported bytes over three passes; candidate wrote none. Twelve
  IDs and ext4 allocation stayed exact. Cap eight still merged 12→5.
- In the independent native 96-pack owner fixture, default locality wrote
  zero. Digest and explicit 1 MiB stage controls both wrote the unchanged
  4,477 + 4,502 + 4,495 = 13,474 reported bytes. Three close/reopen epochs
  for each arm left every ID, extent allocation and pending retire count
  unchanged. All 288 signed payloads and deep verification matched in
  each ordinary and race lane.
- Five focused ordinary and five focused race groups passed. Each lane
  ran all 13 existing crash cuts and the identical/mixed/compressible/
  corrupt replacement controls. Two focused retire-all groups also
  passed. Both Linux binaries and exact patch/reversal independently
  verified. This is bounded qualification, not the full authority suite.
- No relaxation of stage, source or free-space limits. First holdout
  incorrectly used the in-process digest default for the CLI locality
  case; that original result is preserved as the now-explicit control.

Reproduction: `bash ma5016/run.sh`, then
`bash run-tools/accept-maintenance-remote-patch.sh ma5016` on the pinned
owner. Candidate and reverse patches are in this directory; raw phase
receipts and immutable executable hashes are in raw/.
