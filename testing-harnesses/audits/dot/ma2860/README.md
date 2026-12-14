# MA2860 — Full native reopen follows dense locator binding

The same 4,096 immutable V2 files (four records each) were opened with
a dense, 128-pack, or empty persisted locator manifest, in seven
reversed pairs apiece. Included file discovery, run binding, remaining
index loads, and namespace reopen. All 252 signed 4 KiB responses and
the complete physical pack tree matched; normal deep verification passed
in each lane. The empty gate path never used the fence.

Dense reopen: median paired 0.860× CPU, 0.878× wall, 0.892× allocation,
CPU six of seven and wall seven of seven. Sparse: 1.018× CPU, 1.009×
wall, 0.979× allocation; not a speedup. Empty control was at parity
within run variance, as expected. This is a scoped complete reopen
gain, not a blanket adoption of the 4,096-file-only gate. Next use
[MA2863](../ma2863/PLAN.md) to price intermediate coverage.
