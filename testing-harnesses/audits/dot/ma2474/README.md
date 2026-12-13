# MA2474: skip roster allocation for equivalent replicas

An independent follow-up on the qualified MA2473 descriptor candidate. Only after the incumbent "IfUnchanged and exists and equivalent" decision, keep ordered rows for statistics but skip the unused unique roster and missing-occurrence scan. Discovery, signed identities, preconditions and normal transfers stay unchanged. Require healthy signed empty and repeated-object no-ops with exact statistics and no negotiate, commit or chunk uploads, plus existing ordinary and recursive dry-run checks. The patch is incremental, not applicable directly to the original engine.

## Result
The exact incremental candidate 4fc886770ec08c8e17f464ab6c5e6bbde051a8d7 reapplied with zero fuzz on the separately qualified descriptor planner. All six signed and dry-run tests passed. Empty and repeated equivalent replicas uploaded zero bytes, did not issue negotiation/commit/chunk requests, and kept exact skip/reuse statistics. This confirms the allocation avoidance path, not an additional network saving versus the stock skip behavior.
