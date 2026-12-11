# MA1627: port the ordered history prune planner to DF73/74

Pinned DF73/74 `6a060cad098a2347326645d02fff33bf072a0d93`,
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Standalone patch](verified-history-prune-df7374.patch).

Port the audited cursor and planner from [MA1298](../MA1298/RESULT.md)
and [MA1325](../MA1325/RESULT.md). The incumbent decoder and planner
text in both transplant regions was still byte-identical to DF69/70.
The legacy helper remains available for existing test callers. Ordered
snapshot rows stay borrowed; an unordered or tied sequence retains
the sorter. One parser validates persisted rows; prune projects
only the fields it needs, then uses the same journal frame writer.

Focused and race used real checkpoint reopens with overlay writes,
wide and deep histories, point/prefix and age/keep-last selection,
and no-op controls. Reports and serialized journal payloads exactly
match the legacy path; after apply and reopen every expected retained
history is still available. Same producer table, new source seal,
zero-fuzz reconstruction and both Linux target builds.

[MA1302](../MA1302/RESULT.md) and [MA1319](../MA1319/RESULT.md)
carry the earlier performance evidence. No current-engine timing
claim in this isolated port qualification, no new format or default.
