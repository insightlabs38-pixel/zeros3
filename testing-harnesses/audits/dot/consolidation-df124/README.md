# ZeroS3 post-DF124 consolidation

This describes the initial milestone. See the [current audit checkpoint](../STATE.md) for later additions to the same cumulative patch.

## Base and replay
- Complete DF124 source: `f6020da0439d4ae0cfb017bd66b943afba88cefd` (engine `9ad1f5781e42094dc7573beacee8df0a469fac7a`).
- Separate baseline merge: [425144a3](https://github.com/insightlabs38-pixel/zeros3/commit/425144a325d2a13ae65b659a065b586337495f24). Its first parent is the previous audit, second parent DF124. The complete canonical tree was imported; the audit subtree was preserved byte-for-byte.
- Native commits, in order: `5a85cb32`, `d13aa64c`, `9c29757c`, `d434ea4f`, `4c963b62`. Final engine blob `af81a8dea69a01b84ea93e6dced379d0d6798139`.
- [Ordered patch](df124-consolidation.patch) is for a disposable checkout of the exact DF124 base: `git am df124-consolidation.patch`. The [original replay receipt](https://github.com/insightlabs38-pixel/zeros3/blob/64dac01cdf816d89cd1cd18a3cc100bdb189bcb7/testing-harnesses/audits/dot/consolidation-df124/replay.log) verifies the original engine and five test files. Imported history and audit artifacts are not in the portable delta.

## What changed
- Storage: bound archive/codec scratch and unused cache copies, share SQLite's validating node parser, and remove needless Parquet recipe and opaque-page copies while retaining DF115's verified page memo and fallback.
- Namespace: bound snapshot inventory, batch mapping and preparation, reuse verified catalog scratch, stream stats totals, and retain only the transaction predecessor actually needed. A successful checkpoint worker now rechecks late debt only after advancing publication.
- Remote/maintenance: retain full proofs while reducing backup traversal, carry and buffer work. Preserve the release just acknowledged at the tombstone cap, exact retirement order, protected roots, disk-floor observations and the verified no-staging singleton path.
- Serving: preserve DF123's page-held LIST descriptors and add bounded scratch; keep wire bytes while bounding wide peer replies and commit sizing. Readiness now reports the actual HTTP/TLS listener. [Provenance and overlaps](provenance.tsv).

## Measured on the final candidate
- Same-host stock/candidate/stock controls: packed CAR whole reads used 18,090→14,074 allocations per operation (21.26→20.69 MB). No consistent CAR latency win.
- Stats on the 2,048-version footprint used 3.44→3.19 MB and 6.11→5.11 ms; candidate beat both stock flanks in all three rounds. This is one history workload, not overall service throughput. Snapshot-open and deep verification controls did not establish an elapsed win. [Panel](final-panel-summary.json) and [raw rows](final-panel-rows.tsv).
- Signed CLI under the single-source cap: 20,898→0 reported temporary pack-writer bytes across three epochs. Pack IDs, 98,304 bytes of local ext4 allocation and signed bodies stayed exact; cap eight still merged 12→5. This is not device IO or final disk savings. [CLI evidence](final-cli-maintenance.log), [HTTP/TLS readiness](final-cli-readiness.log).
- A deterministic busy-checkpoint case left 121,920 bytes on the pre-fix candidate and zero after correction. Adopting the checkpoint and independent full replay returned the same namespace; the original debt bound and crash cuts remained unchanged. [Control](blocked-debt-control.log), [current ordinary](checkpoint-focused.log), [race](checkpoint-race.log).

## Validation and handoff
- `scripts/validate.sh fast`: **PASS**, 2,131 passed and 292 skipped. The unchanged strict retire-all lane of `scripts/validate.sh authority`: **PASS**, 2,389 passed and 282 allowed skips.
- The strict native authority lane had 113 passes, 11 allowed skips and one failure: `TestAuthorityPersistenceLossModel` could not trace its own children (`PTRACE_TRACEME: Operation not permitted`). The overall authority command exited 1, so full qualification is partial, not green. Run that gate on a Linux runner with working child tracing.
- Restoring the historical source pins and real scratch capacity did not change the gates. Six executable fixtures that had been skipped because Go attempted VCS stamping in an unversioned temporary directory all passed with isolated Go fixture configuration; the original strict lane was then run unmodified, reusing its complete passes. [Gate summary](standard-gates.summary.json), [per-test statuses](standard-gates.tests.tsv) and [recovery details](gate-recovery.txt).
- Scoped portfolio race passed 31 groups, including 24 existing crash-boundary cases; the checkpoint revision then passed six relevant race groups and five retire-all groups. Bounded structured-recipe fuzzing ran 28,774 inputs before the checkpoint-only change. Both final Linux builds passed.
- Gate input is the exact canonical code/test projection proven by [source-tree receipt](source-tree-proof.json); audit-only standalone experiment sources were not turned into routine tests. [Legacy source pins](legacy-blobs.txt) were restored; no gate, test expectation or disk-floor change.
- [IDEAS.md](../IDEAS.md) retains unported opportunities including cohort scheduling, same-device scratch accounting, dense archive read amplification and checkpoint pressure. No upstream merge, DF125, or resumed audit.
