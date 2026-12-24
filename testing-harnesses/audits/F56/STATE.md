# F56 state

Status: complete
Owner token: 3a0bf614427b6070b30636990fd5dee5
Lease: released 2026-12-24 at closure (claimed 2026-12-24T15:19:36Z by owner token; last renewal 2026-12-24T17:52:41Z).
Branch: audit/f56-build-artifacts, directory testing-harnesses/audits/F56 only. Branch base 71678f1da (audit base used by F31-F55).
Engine pin: research/next d1a28c22c (DF164-DF167 COMPLETE and INTEGRATED; report-only commit over the tested tree 5eca37281,
engine blob ca04c184dc20f8353691dccc71b1bb361f26540d; fast and authority gates pass on 5eca37281 per DF167 raw/gate.txt).
DF168 and DF170 READY (not integrated), DF169 and DF171 active, all on d1a28c22c: read-only, not depended on.
Predecessor: the prompt names F55 (audit/f55-image-histories), which is active (claimed 2026-12-24T13:07:19Z, renewed
91833dec9). The user authorized running two audits in parallel (timeline message 2026-12-24T10:00:24Z, "because of the delay
you have permission to run 2 in parallel"), so F56 does not wait for F55_COMPLETE, does not treat F55 as abandoned and does
not touch its branch. Closed predecessors verified 2026-12-24T15:19:36Z: F54_COMPLETE 32d7aa549 on audit/f54-mixed-field-numerical and
F53_COMPLETE 3e4982428 on audit/f53-hardware-aware, author and committer insightlabs38-pixel, no trailers, leases released.

## Notes
- Held-out data were named in FROZEN.md (369224c0a; addendum 74aaa7d61, addendum 2 8efb16fe0) before fetch. The candidate did
  not change after addendum 2 except the generated rgProducerSource constant (c2087ec70 -> 08fd9ff25; 9de87e0aa -> e5c269dcc).
- research/next moved to 11517b73b (DF168-DF171 integrated) during the audit; the patches target d1a28c22c.

## Remaining obligations
None. Follow-ups are proposals only (README path to production, IDEAS.md).
