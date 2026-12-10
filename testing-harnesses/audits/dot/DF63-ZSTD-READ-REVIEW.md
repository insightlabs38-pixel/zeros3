# DF63 native Zstd range review
- [MA806](MA806/RESULT.md): standalone validated predecessor ring bound, zero-format change. [MA805](MA805/RESULT.md) isolates its memory savings from the optional owned-history cap and records early, late, crossing and no-reach results.
- [MA809](MA809/RESULT.md): independently qualified owned history, with one standalone ring+history patch and a separate after-MA806 increment. [MA810](MA810/RESULT.md) confirmed signed authority allocation savings but not a uniform CPU gain. [MA821](MA821/RESULT.md) found the larger store-purged text slowdown did not reproduce; till a broader deployment comparison, keep history available separately.
- [MA808](MA808/RESULT.md): selective model admission showed large conditional benefit in normal tar streams, but one crossing control was slower. [MA811](MA811/RESULT.md) repeated the control; [MA812](MA812/RESULT.md) is a separate checked patch that skips unused setup in verified ranges. [MA818](MA818/RESULT.md) qualifies that composition as a single pinned patch. Reverse entropy-state prefix held.
- [LR376](LR376/PLAN.md) restart/workspace research, [LR377](LR377/PLAN.md) sparse head geometry, and [LR378](LR378/PLAN.md) exact entropy/sequence reuse. The helper in [MA800](MA800/RESULT.md) has no production caller.
- Only `audit/dot` was written. These are reviewed, pinned patch files, not deployment or integration with active DF64.

## Patch source identity
MA806 now carries the verified DF63 source stamp. Do not stack independently stamped patches verbatim: after composing logic, regenerate one stamp on the final source, compare all per-kind fingerprints, and rerun producer identity and the targeted behavior scope. This is required again when moving to a different upstream baseline.

- [MA817](MA817/RESULT.md) is a separate table-immutability correction with exact concurrent replay, strict source identity and two builds. Not part of the ring/history performance ratios. Regenerate one producer source stamp if combining them.

- [MA818](MA818/RESULT.md) is the reviewed 3-change combined patch, verified engine source stamp, scoped authority/race checks and both Linux builds. Independent correctness MA817 and experimental read-ahead not mixed in.

- [MA827](MA827/RESULT.md) qualifies the exact read-ahead cap only after MA818. Tests and CPU gate differ from the held original-base experiment, so keep it as a distinct optional add-on. [MA824](MA824/RESULT.md) records the post-stack effect.

- [MA828](MA828/RESULT.md) is an independent retained restart-storage patch with exact split semantics and a separately recorded skip-heavy CPU question. Not part of MA818/827.

- [MA831](MA831/RESULT.md) verified real legal skip-rich objects. Worst short lookup was ~1 μs in an enriched scenario, without evidence of material end-to-end impact. Keep simple MA828; do not add a sparse map now.
