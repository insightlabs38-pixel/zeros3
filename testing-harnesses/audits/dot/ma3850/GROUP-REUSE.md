# Group reuse as a control for materialization ceilings

A hosted, deterministic model prices 180 combinations of request
order, extent geometry, cache capacity and a whole-read switch.
At four pages per verified extent, 128 independent probes with no
reuse cost 16 MiB; a 1/16 switch cuts that to 4.25 MiB. But where
sixteen local entries already cover eight repeated extents, the
same threshold costs 4.25 MiB versus 1 MiB with reuse alone.
A single extent touch stays 128 KiB in both policies.

This counts logical source demand only. It deliberately models a
complete verified extent as reusable, not the current CAR/TAR
reader. If measured seeks can share source-local verified bytes,
repeat the native ceiling test under pressure before selecting a
fallback. Do not infer a default or a physical I/O gain.
