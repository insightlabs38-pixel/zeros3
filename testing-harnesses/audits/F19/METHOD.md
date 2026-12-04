# F19 method

## Engine and hosts
DF32 engine at `195bb29` (tested engine `923d85a`, identical `zeros3.go`), built with the repo-pinned go 1.27.0 in a
disposable detached worktree. Research code lives in build-tagged test files (`code/zeros3_f19_test.go`,
`code/zeros3_f19_read_test.go`, tag `f19`) copied into that worktree; no engine source is modified. One 4 vCPU host,
local disk; CPU is process user+system time (getrusage), allocation is st_blocks*512 over the store without the
disposable `plan-cache` and `remote-cache` directories.

## Workload
Dev: F18's dev manifest byte for byte (2502 public npm objects, 154.8 MB; code/fetch_f19.py). The trace generator
(code/make_trace.py, seeded) turns it into 2520 chronological operations in 8 epochs: each version family is one key
overwritten version by version (versions spread evenly over the epochs; history retained); mime-json also publishes
each version under a second key (identical content); ts-js rolls back once (an earlier version re-PUT as current);
esb-elf keeps a sliding window (prune keep-last 2 after every epoch from epoch 3); collections arrive as per-package
bursts at seeded epochs; tgz, random and small files spread over epochs; the last epoch deletes one alias key and two
collection files. Controls inside the trace: unrelated overwrites (16 random 1 MiB and 256 random 4 KiB files paired
on one key each) and one identical same-key re-PUT.

## Lanes (write-time phase, in process)
The trace is replayed through `PutObject`, `DeleteObject`, `PlanHistoryPrune`/`ApplyHistoryPrune` at GOGC=25 (the
CLI's offline GC setting; no soft memory limit in process). After each PUT, a lane may run a write-time action:
- `cdc` none (deferred reference).
- `epoch` at each epoch end, one optimize pass with `defaultServeOptimizePolicy()` over the families (DF27
  `optScopeOf`) written in that epoch (the DF27 scheduler with an epoch-sized settle and no work budget).
- `ard` when a PUT replaces a key's content: one optimize pass scoped to that key, serve policy without
  representations, discovery replaced by a hook whose only candidate is the predecessor -> arriving content.
- `ardstar` the same pass, but every retained version of the key is offered the arriving content (re-root).
- `fwd` the arriving content -> predecessor, order `oldest` (the newest is a delta).
- Admission (`F19_GATE`): skip the action when a bottom-128 MinHash of content-defined gear-hash samples (computed
  from the bytes in hand at PUT, about one sample per 64 bytes) estimates the predecessor/arrival resemblance below
  the gate.
Actions run synchronously after the PUT returns, so PUT latency excludes them; action latency is reported separately
(what an inline design would add before the acknowledgement, or a deferred worker's job time).

## Drains and metrics
Each lane's final store is copied and drained by separate CLI processes: `noopt` = gc, repack -recompress
-max-live-percent 100, compact, gc, verify -deep (what the write-time action alone keeps once CDC maintenance runs);
`full` = authority optimize -apply first (the eventual state). S0 = cdc lane noopt, Sopt = cdc lane full.
retained = (S0 - Snew) / (S0 - Sopt) for Snew = a lane's noopt result. Per-epoch snapshots (store closed, copied,
reopened) are drained CDC-only for the time series. After every drain, every current version (served GET path) and
every retained history version of every key the trace touched is read in full and hashed against both its manifest
and the state the trace implies (prune keep-last 2, deletes archive the current version).
Per-family cost map: the same lanes on the trace filtered to one family group in a store of its own.

## Holdout as fetched
Every listed version was fetched (no skips). The swc-node binaries are about 10.7 MB each, not the ~50 MB HOLDOUT.md
expected, so the windowed encoder path above 32 MiB was not exercised.

## Exploratory arms (after the holdout; not frozen rules)
- Exclusion (F19-009): one in-process `AuthorityOptimize` on a copy of each split's `cdc` final store with the CLI's
  default optimize policy (mixed profile, order newest, depth 2, bases 2, 4 candidates, region discovery,
  localities 0,32,256), unscoped, scoped to every trace family (DF27 `scopes`), or scoped without the families whose
  every content-changing overwrite scored below 0.05 at arrival (code/excl_scopes.py). Then the CDC-only drain and
  the full read-back. Holdout repeated three times, dev twice (optimize only for the repeats).
- Repair (F19-003): each split's `epoch` final store copied, `authority revert -all`, then the full drain and
  read-back. These lane stores had not been gc'd, so the CDC chunks were still present and revert took 0.07 CPU-s;
  after a gc it would re-materialize CDC from the body records (not measured).
