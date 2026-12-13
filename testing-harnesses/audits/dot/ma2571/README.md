# MA2571: construct provably distinct read plans with implicit ordinals

Use the existing union-find ownership pass to prove every chunk is
used only once. For qualifying ring schedules, keep the same ordered
fresh-read and member arrays without allocating identity read IDs or
use counts, next-use storage, or retention heap work. Fewer than
256 reads or any repeated chunk uses the exact prior machinery. In
particular a repeated chunk with zero reuse budget is still the
fallback, not an assumed no-repeat shortcut.

Preserve logical hash order and physical issue order. Test actual
distinct and reused native plans, exact old-vs-new event streams,
the count boundary and focused damaged proof/report equivalence.
This is the simplest direct-encoding implication of LR753, not the
RLE or sparse replay extension.

For 837 distinct real read events, planner allocation fell from
40,136 to 18,112 B at the 64 MiB reuse budget. The exact same
physical read order, member events and count array were
reconstructed from the implicit representation. The 846-event
reuse control and nine-event small control had unchanged
allocations and plans. All four focused and two race groups passed.
This is measured planner allocation and verified native proof,
not a full-store runtime or resident-memory result.
