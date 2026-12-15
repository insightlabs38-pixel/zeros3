# MA3726: qualify the zero-cache one-pass history planner

On the pinned DF104/105 owner, compose checked projection, guarded selection,
and exact reserve as in MA3686. Use segmented retirement output instead
of a second sizing cursor only when the captured generation actually has
its application page cache disabled. Keep small, cutoff-date, no-table
and nonzero-cache behavior; no disk cache prediction and no format or
apply change. At or beyond 512 selected rows, append in bounded 1,024-row
groups (with an exact one-row need where larger) and flatten once. Retain
the original receipt order, nil/empty shape, counts, error precedence and
independent live-overlay checks.

Recheck actual checkpoint+overlay plans, exact journal non-mutation and
observed checked page count with disabled cache, then existing apply,
restart, prune validation and both architectures. This qualifies behavior
only; MA3716 is the direct paired allocation/latency result.
