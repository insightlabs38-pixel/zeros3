# DF94 independent audit handoff

**Preferred:** [MA3046](ma3046/README.md), a single patch against
`2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Do not stack stamped
patches. All 42 focused and 42 race groups passed on this source,
along with exact patch reapply, portable restore and both Linux builds.

- Preserves DF94's matching, source-cache cap, and window-index changes.
- Includes [MA3039](ma3039/README.md) and [MA3040](ma3040/README.md);
  the latter's packed-repeat delta improvement remains scoped to
  shared base rows, not incoming parsing or first-write throughput.
- [MA3045](ma3045/PLAN.md) is independently checking DF94's existing
  fast-suite failure. The DF94 port release does not claim that suite
  passed, nor does it include a test-only fix.
- [MA3041](ma3041/README.md) held the flat snapshot-session index;
  [MA3049](ma3049/README.md) is an independent qualified same-handle identity patch; do not stack these stamped files.
- Apply [the earlier portfolio](DF9293-AUDIT-HANDOFF.md) only if still
  on the DF92/93 owner. No writes off `audit/dot`.
