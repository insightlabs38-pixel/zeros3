# F12 method

1. **Pin and claim.** Read 00_CAMPAIGN_START.md and F12_ENGINE_ARCHITECTURE.md in full; confirmed
   DF26 and DF27 terminal closes on origin/research/next; audited e8e86c5 (DF27 close) because F12
   must assess the DF27 scheduler. Leased F12 on audit/df-f7-f14 and renewed every 10-15 minutes.
2. **Inventory (I).** code/srcmap parses zeros3.go with go/ast: functions with line spans and
   sections, package-level variables classified (value, composite, sync, init-call, func-hook),
   environment reads, call edges, and a name-based reference count from main and from tests. The
   `deadcode` tool could not type-check the go1.27 standard library and rebuilding it was not
   permitted here, so reachability is name-based (interface dispatch shows as false test-only).
3. **Screen hot and maintenance paths (S).** Read the optimizer pass, DF27 scheduler, remote
   client and disk cache, cache implementations and codec helpers named in the report, looking
   for per-pass work that ignores scope, unbounded handles, lifecycle leaks and duplicates.
4. **Reproduce (R).** Overlay tests in code/ are copied next to zeros3.go at e8e86c5 and drive the
   real engine: a matched store of N text families, scoped vs whole optimizer passes measured with
   getrusage CPU and /proc/self/io; CPU profiles of the slices; open/read/Close cycles against the
   in-process DF22 remote counting cache handles and client read loops; repeated plan-only passes
   for determinism; the disk cache driven directly for handle counts and the process limit.
5. **Patch (P).** Smallest change that removes the measured cause, in a detached worktree; a
   differential or regression test in the patch; `git apply --check` and tests in a clean worktree;
   focused subsystem tests and -race on the focused set; before and after kept in raw/.
6. **Classify.** Status per the campaign (CONFIRMED with the kind of proof, PROBABLE, UNCONFIRMED);
   severity CRITICAL/HIGH only for data loss, wrong bytes, bypass or major correctness, durability
   or resource failure; optimization gaps not inflated.

Decisions taken while the owner was away are in STATE.md.
