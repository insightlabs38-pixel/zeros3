# MA1778: offline GC prototype retires emptied directories from the existing delete list

Pinned native DF79 engine blob: `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Test-only instrumentation; not a production change. After native applied chunk deletion, the candidate walks the same sorted list and attempts nonrecursive removal of the affected canonical chunk leaves and their parents. Dry run retains the original plan and does not retire anything; no action occurs during online publication. Previously stranded empty shards unconnected to this pass are not visited.

| Expired out of 2,048 | Remaining physical directory bytes, original → prototype | Full offline GC, original → prototype (two order-rotated pairs) |
|---|---:|---|
| 512 (25%) | 9,281,536 → 7,245,824 | 41.06→51.19 ms; 38.92→46.49 ms |
| 1,792 (87.5%) | 9,281,536 → 1,728,512 | 73.17→71.45 ms; 70.15→77.03 ms |

497 / 1,844 directories removed. All eight scratch arms verified the expected native delete count, survivor count, and exact ordinary signed survivor reads. Measured ext4 directory blocks only. The heavy case lacks a consistent timing effect; the lighter case cost 19–25% more GC wall time. Separate LR591 evidence shows a subsequent ingest penalty when the removed directories are reused. Do not enable by default.

Copy `ma1778_test.go` into the pinned root and use `python3 generate.py zeros3.go` **only on a disposable source copy**, then gofmt. Run `go test -short -v -count=1 -run '^TestMA1778PiggybackNativeOfflineShardCleanup$'` with **GOTMPDIR** on ext4. No actual store outside the test has been changed.
