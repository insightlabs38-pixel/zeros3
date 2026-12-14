# MA3209 · Combined point-only authority and walked-root length

Exact owner e2a62797, engine f116e8fe. Combined stamped engine
7fe9184f4a4570cbe5af3ad2e29de434585946fd. Select this or the inventory-only MA3207 artifact; do
not apply both or stack generated stamps.

Copy/Restore keep the initial authority-versus-CDC choice but do
not enumerate unrelated body records. The root read that begins
the actual reachability walk also checks the manifest length, so
a separate size-only load is unnecessary. Physical component
presence/length, base/depth validation and normal global Verify/GC
inventory behavior are preserved.

The targeted tests refused a deliberately wrong manifest length
against a valid pinned root in each authority layout, then validated
the exact healthy root and the original copy/restore suite. The
individual effect measurements are MA3204 (whole inventory) and
MA3205 (additional root read), not a new signed latency result.

16 top-level normal and 16 race groups passed, including both
authority layouts, original conditional Copy, retained Restore,
and global GC missing-base refusal. Both Linux builds and exact
forward and inverse passed; no owner branch or format change.
