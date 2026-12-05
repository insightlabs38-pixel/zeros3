# LR41 reproduction

Use Linux amd64, Go 1.27.0, Python 3, the pinned DF39 commit, and a writable compiler cache. Copy this directory to a writable scratch location. Do not test with live authority data. Native runs copy generated fixture stores into test-owned isolated directories. See [LR37](../LR37/REPRODUCE.md) for fresh text-wide, ladder-wide and binary-wide; the harness constructs DF32 and the same-base fanout control. All variants are independent DF39 diffs, not stacked.

```bash
bash code/reproduce.sh analysis "$REPO"
export MA65_FIXTURES=/tmp/LR37/tmp/native-fixtures
bash code/reproduce.sh trace "$REPO"
bash code/reproduce.sh timed "$REPO"
bash code/reproduce.sh union "$REPO"
bash code/reproduce.sh qualify "$REPO"
```

Choose `CPU_SET` (default 2,5) and `BUILD_CPUS` (default 3,4) according to your host. Timed mode takes several minutes, consumes repeated compile/copy/cleanup work and should be isolated from other measurements where possible. The reported full-width proof gates use ordered canonical authority records and exact planner state, not just count checks. Lab observation and `getrusage` seams are absent from the reusable patches. The old MA65 tapes can be reloaded by their immutable commit; current traces may contain slightly different real in-flight order. Only the trace-driven model and randomized synthetic controls have seed-fixed order. The 96 MiB option is a lab capacity control, not a tested default or a patch.
