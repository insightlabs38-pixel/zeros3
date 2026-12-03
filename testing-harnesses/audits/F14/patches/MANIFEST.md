# F14 patch manifest

## F14-001_collect_requires_reachable_store.patch (F14-001, CRITICAL)

- Base: e8e86c5 (DF27 close). `git apply --check` clean on pristine e8e86c5 and on research/next 57b83ea (DF28 active, provisional).
- SHA-256: 32c513f72fcdca020b0c02a61f51c3ec24c01b209e39dc967efaf7c25f4ba74e
- Scope: `zeros3.go` `remoteCollect` (+9 lines), new `zeros3_f14_collect_test.go` (`TestF14RemoteCollectLostStub`).
- Change: after the F8-001 stub probe, collect runs the store's own non-deep reachability scan (`reachabilityScan(false, nil)`) and refuses, deleting nothing, unless `rr.OK()` (journal replays, every live manifest and chunk is locatable). This is the same fail-closed gate local GC already uses before deleting (section 13b). The scan reads local metadata only; no remote request.
- Reproduction before/after:
  - unpatched e8e86c5, test: both cases delete bodies (`raw/p1/p1_unpatched_control.txt`); real binary: `code/x3_collect_lost_stub.sh one|all` deletes 1 / 6 bodies, restore then reads 5/6 and 0/6 (`raw/recheck/x3_collect_lost_stub_e8e86c5.txt`).
  - patched: both cases refuse, 6/6 bodies kept, restore reads 6/6 and verify -deep OK (`raw/p1/x3_patched_binary_e8e86c5.txt`).
- Verification (clean worktree at e8e86c5):
  ```sh
  git apply --check F14-001_collect_requires_reachable_store.patch && git apply F14-001_collect_requires_reachable_store.patch
  go test -count=1 -v -run 'TestF8|TestF14|TestDF22Remote|FuzzDF22|TestDF23NativeRemoteSpans|TestDF23Remote|TestDF23ReadIndexParse|FuzzDF23ReadIndex|TestDF23RebalanceRecodeOffload|TestDF23ColdManifestsSeparate|TestDF23DiskCache|TestDF23RecodeCrashCuts|TestDF26RemoteLowDisk|TestDF26DiskFullRecovery|TestDF27SweepRemoteStaging' .
  ZEROS3_DF26_FULL=<empty 24 MiB tmpfs> go test -count=1 -run 'TestDF26RemoteLowDisk|TestDF26DiskFullRecovery' .
  go test -race -count=1 -run 'TestF14|TestF8|TestDF22RemoteOffloadReadRecallCollect|TestDF22RemoteRetireThroughGC' .
  ```
- Expected: `TestF14RemoteCollectLostStub` fails unpatched and passes patched; all listed tests pass.
- Observed: 23 PASS + 2 SKIP without the tmpfs env, the two DF26 tmpfs tests PASS with it, focused race PASS (`raw/p1/p1_patch_regress.txt`, `raw/p1/p1_patch_race.txt`); at 57b83ea with the patch, F14/F8/DF22 collect and the F12 tests PASS (`raw/p1/p1_patch_on_57b83ea.txt`). Go 1.27.0, linux/amd64, 4 vCPU, ext4 (`raw/p1/toolchain.txt`).
- Limitations: proof-of-concept quality, reviewed for the one function only. Collect now refuses while any live data is missing or damaged anywhere in the store, not only in the cold tier (fail closed, like local GC); an operator must repair or forget the damaged objects first. The scan cost is that of `verify` without `-deep` (metadata of every live root); not measured on large stores. Bodies whose stubs are lost and whose objects were later deleted by the operator are kept until a future collect sees a clean store, which is the intended direction. Full suite and full `-race` NOT RUN. Real S3 providers NOT RUN.

Integration: development landed identical change lines at `8915546` (DF28 active, provisional) during F14; `TestF14RemoteCollectLostStub` and the real-binary X3 (both variants refuse, 6/6 readable, verify -deep OK) pass there: `raw/p1/dev_integrated_8915546.txt`, `raw/p1/x3_dev_8915546.txt`.
