# MA3766: verify concurrent incarnation lookup on the clean root FIFO

The measured root fix has durable sequential signed replacement and
newest-incarnation FIFO coverage. Add an independent concurrency gate
on the exact clean patch: four key-disjoint writer lanes replace/drop
immutable roots, independent workers apply pressure, and readers take
signature snapshots. A null cache result is permitted during a race;
returning a different incarnation under the same requested signature
is not. At quiescence, reinstall the current roots and verify charge,
stable identity, current FIFO markers and bounded retained root tickets.

No file format, default mutation policy or network operation. This adds
normal/race evidence without rerunning prior full producer or signed
fixture groups, and makes no timing claim.
