# MA138 active: native shared resident-extra credit screen

LR84 motivated reducing buffer ownership without making a short writer wait for an unrelated stalled disk write. This research patch gives each writer one private buffer and borrows shared extras when its consumers lag; released extras return to the pool rather than accumulating until close. Not yet qualified at this checkpoint. Limits live ownership, not GC retention.

Recreate against the preferred MA137 source (see STATE.md) with the staged patch or design138.py followed by gofmt. Add resident138_test.go to the disposable root. Strict pipe test starves a domain then runs a later writer through its private buffer before the first pipe drains. Hold completed workers open while measuring retained buffers and heap in delayed-arrival burst comparisons. Compare legacy ring, shared16, shared32 and nonbinding 112 credit controls. Test native pack identities, crash recovery and sticky errors before deciding.
