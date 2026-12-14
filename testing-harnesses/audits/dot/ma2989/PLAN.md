# MA2989 · Preferred integrated portfolio with the query-ordinal patch

Compose the MA2986 qualified query change with MA2973's
qualified DF92/93 audit and stats-correctness artifact.
Regenerate one source stamp. Use MA2987's exact signed scope
as a gate: the large wide query must reduce allocation by at
least 10% and CPU must not regress more than 10%. The held
physical discovery speed experiment and tagged-hit experiment
are excluded. Verify signed query and snapshot oracles,
stats-walk continuation, concurrent inventory and abrupt
regroup under normal/race, plus both Linux builds. This gate
is for intersection coverage, not a rerun of all prior suites.
