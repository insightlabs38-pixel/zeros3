# MA65 reproduction

Use Linux amd64, Go 1.27.0, Python 3, the DF39 commit, and several GiB of writable Go compiler cache. Copy this directory to a writable scratch path. Use only generated fixtures. `MA65_FIXTURES` is the LR37 [fixture parent](../LR37/REPRODUCE.md), with fresh `binary-wide`, `ladder-wide`, and `text-wide` child stores, not captured planner-cache files. The harness constructs DF32 and fanout itself. Override `CPU_1`/`CPU_2` for your sandbox and keep order reversal; the native matrix is substantially slower than the kernels.

```bash
bash code/reproduce.sh kernels "$REPO"
MA65_FIXTURES=/tmp/LR37/tmp/native-fixtures bash code/reproduce.sh native "$REPO"
MA65_FIXTURES=/tmp/LR37/tmp/native-fixtures bash code/reproduce.sh trace "$REPO"
bash code/reproduce.sh qualify "$REPO"
```

Reproducer compiles each candidate from unpatched DF39; patches are independent except `selected`, which composes status, positions, inventory, pieces and sources as a test. `instrument.py` and `index_trace.py` are lab only; standalone builds use no instrumentation. Seeded store contents, normalized report and authority-byte digests are deterministic. Timing, concurrency interleaving, optional cache/index recency and memory counters can vary. The replay is deterministic given its published tape; re-capturing asynchronous traces can produce another legitimate tape.
