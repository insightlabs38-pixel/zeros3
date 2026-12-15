# MA3362: qualify the measured ordered, validated prune planner

Promote only MA3354's measured fourth arm on the pristine
DF103 source. Preserve exact result allocation and ordering.
Protected base-table rows use the existing full history-root
validator and avoid per-version materialization; overlays
and selected history still use the incumbent value rules.
The old decoder handles every validation failure. Leave
single-key behavior and testing helpers available.

Native gate: protected, sparse, dense and single-key plans
through real checkpoint reopen; count-only reader pinned
during a real generation swap; incumbent prune/snapshot
tests; producer stamp, both architectures, exact inverse.
No default before the full gate.
