# F8 patches

| file | finding | base | scope |
|---|---|---|---|
| `F8-001_collect_fail_closed.patch` | F8-001 (CRITICAL) | `a477f50` | `zeros3.go` (+59/−2: `probeRemoteStub`, `remoteRetireStub`, `remoteCollect`), new `zeros3_f8_collect_test.go` |

## F8-001_collect_fail_closed.patch

What it changes. `remote collect` no longer reads "cannot open/read the stub" as "no stub":
- a new `probeRemoteStub` returns open/read errors (a missing file and a file shorter than the
  magic are the only "not a stub" answers without an error);
- before classifying sidecars, collect probes every `*.pack` in the cold packs directory and
  refuses (nothing deleted) when a pack cannot be read, or when a `ZSRB` stub has no readable
  sidecar whose `id` is its own;
- a sidecar whose `id` differs from its file name is refused;
- a sidecar beside a non-stub file is cleared as a pending offload only when that file verifies as
  the pack of that id (`verifyPackFile`, as `tier move` already does); otherwise collect refuses;
- a `stat` error other than "not exist" refuses instead of retiring;
- `remoteRetireStub` keeps the sidecar live when the stub cannot be probed.
The missing-pack branch (sidecar with no pack: retired from now) is unchanged.

Reproduction before/after. `code/e1_collect_failopen.sh eacces|nosidecar|magic` with
`ZBIN` = unpatched a477f50 deletes the live object (raw/e1_collect_failopen.txt); with the
patched binary every variant refuses and 6/6 remote objects remain (raw/p1_e1_patched_binary.txt).

Verification (clean disposable worktree at a477f50):
```sh
git apply --check F8-001_collect_fail_closed.patch && git apply F8-001_collect_fail_closed.patch
go test -count=1 -v -run 'TestF8|TestDF22Remote|FuzzDF22|TestDF23NativeRemoteSpans|TestDF23Remote|TestDF23ReadIndexParse|FuzzDF23ReadIndex|TestDF23RebalanceRecodeOffload|TestDF23ColdManifestsSeparate|TestDF23DiskCache|TestDF23RecodeCrashCuts|TestDF26RemoteLowDisk|TestDF26DiskFullRecovery' .
# DF26 real-ENOSPC tests: ZEROS3_DF26_FULL=<empty 24 MiB tmpfs>
```
Expected: `TestF8RemoteCollectFailsClosed` fails on unpatched a477f50 (3/3 cases delete the live
object) and passes with the patch; every listed DF22/DF23/DF26 test passes. Observed: exactly
that (raw/p1_patch_clean_worktree.txt; unpatched run in raw/p1_unpatched_control.txt).

Limitations. Collect now refuses outright on any unreadable cold pack, so one damaged unrelated
pack blocks collection until repaired (fail closed, by design; message names the pack). The
verify of a pending full pack reads the whole pack (rare path). Focused `-race` run (TestF8, DF22 remote, DF23 remote span, disk-cache restart): PASS (raw/p1_patch_race.txt). Not run: full suite, full `-race`,
real S3/cloud endpoints, real power loss. A missing sidecar beside a stub is still not repaired
automatically (the remote body survives; a repair path that re-derives the sidecar from the
stub + remote listing is future work).
