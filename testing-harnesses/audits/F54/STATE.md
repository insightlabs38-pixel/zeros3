# F54 state

Status: complete
Owner token: 45f90a4f92889d74c5c4e373fdaa3847
Lease: released 2026-12-24 at closure (claimed 2026-12-24T12:14:55Z by owner token; last renewal 2026-12-24T14:58:52Z).
Branch: audit/f54-mixed-field-numerical, directory testing-harnesses/audits/F54 only. Branch base 71678f1da (audit base used by F31-F53).
Engine pin: research/next d1a28c22c (DF164-DF167 COMPLETE and INTEGRATED; report-only commit over the tested tree 5eca37281,
engine blob ca04c184dc20f8353691dccc71b1bb361f26540d; fast and authority gates pass on 5eca37281 per DF167 raw/gate.txt).
Predecessor: the prompt names F53 (audit/f53-hardware-aware), which is active (claimed cc85f59d9, renewed 6e10de996). The user
authorized running two audits in parallel (timeline message 2026-12-24T10:00:24Z, "because of the delay you have permission
to run 2 in parallel"), so F54 does not wait for F53_COMPLETE, does not treat F53 as abandoned and does not touch its branch.
Closed predecessor evidence (verified 2026-12-24T12:14:55Z): F52_COMPLETE 7b0be7666 on audit/f52-scientific-projections and F51_COMPLETE
7aeabee10 on audit/f51-tenant-economics, author and committer insightlabs38-pixel, no trailers, leases released.

## Notes
- Held-out data were named in FROZEN.md (34404c48c, addendum 7fe5dc5ae) before fetch. Candidate 0001 did not change after the
  freeze. 0002 changes no bytes. The 0003 text gate was revised after its held-out panel (raw/text/panel-text-ho-frozen.tsv), to fix
  five DF135/DF141/DF157 fixture failures (single trailing delimiter read as a table); raw/text/panel-text-final.tsv is the revised gate.
- Frozen 0003 was 779dbf1d8 (engine c65eeb70); the final 0003 is 9a129dd37 (engine 0cea4caf). raw/dev/controls-dev.txt
  was made at closure from a fresh dump of the dev set by the same lab code (external coders are lab oracles only).

## Remaining obligations
None.
