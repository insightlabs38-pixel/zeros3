# LR1008: exact budgeted pricing scales only when live sharing decomposes

Build connected components through releasable resources' owner edges.
Pinned resources contribute no release and need not connect a decision.
For each component, enumerate root subsets, retain the non-dominated
(temporary bytes, gain) options, then merge these frontiers under a
single global staging cap. Keep exact chosen-set witnesses; all costs
are model units, not physical store measurements. Reproduce with
`node lr1008/oracle.js`.

All 288 twelve-root cases match brute force on gain and minimum staging.
Disconnected controls visit ~46 masks per case vs 4096 monolithically.
Active bridges inflate that to ~3079; pinned bridges do not.
At 48 roots in eight synthetic groups, max live component size is six
and peak combined frontier stays under 139 options; fewer than 460
local masks on average. Do not read this as a general bound: active
cross-group bridges make components as large as 48 and defer all 128
trials under the enumeration cap. Pinned versions can still consume disk;
their pinned resources just do not help a retirement selection.

Only use exact planning when actual tracked connectivity is small and
headroom is known. The aggregated staging budget is conservative for a
multi-step execution, and byte-unit gain cannot replace measured pack
release. Require the native shared-sibling controls before proposing a
planner. No engine or default changes.
