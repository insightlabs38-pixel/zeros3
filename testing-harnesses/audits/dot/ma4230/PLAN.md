# MA4230: replay both real DuckDB footer request shapes directly

No new representation format or engine policy. Use the exact MA4222
native layouts and immutable files. Read saved LR1012/LR1018 trace
inputs, replay default 1.4.2 disjoint metadata and default 2.0.1
overlapping metadata, and require identical prefetch-off scopes.
For every pair and layout, independently compare complete native
and signed bytes. Attribute packed representation-source bytes with
parsed metadata cache disabled and populated within each pair.

The same logical query result can have different physical footprints;
client offsets are not a device benchmark. Both versions need to
clear the tradeoff, including the cost of retaining an extra frame on
the large fixture, before any default discussion.

Preregister from separate MA4222 suffix/whole probes: on the newer
overlapping default pair, same two cold scopes should save about
49 KB of source vs End-64, below the older disjoint pair's 65.5 KB
because overlap remains. The wider row may open one more footer
component. Compare with prefetch-off and both parsed cache budgets;
do not assume an unavailable component cache is warm.
