# MA3433: clean exact owner redo preflight
Qualify the MA3429 contiguous-window and scratch arm independently.
The owner still authenticates every unit and compares every existing
frame in journal order. Only contiguous intervals participate in a
window. Failures disable prefetch, returning to the original exact
per-unit reads and first actionable error. Whole logical journal proof,
redo/quarantine writes, durability and file format are untouched.
Verify independent first-error controls plus real loss, tear, hole,
redo idempotence, gap refusal and both Linux builds.
