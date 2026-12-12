# MA1784: bounded singleton-leaf credit at the actual archive pack target

Pinned DF79. Test-only opt-in pricing change, scoped to exclusively owned scratch stores. For a stock rejection with at most 256 deferred records, credit only an ext4 leaf whose one existing entry is exactly the candidate file; no parent credit, no new directory deletion. Use the optimizer's 1 MiB target / 128 KiB minimum in native compaction, two order-rotated pairs, and verify every retained object's final 4 KiB signed range on reopen.

| Cohort | Effect of credit | Extra pack bytes |
|---|---|---:|
| 6 all-live incompressible | 40,960 B net whole-fixture reclaim | 98,792 |
| 7 survivors after removing 49 | 45,056 B net whole-fixture reclaim | 115,244 |
| Same expiry with 0.35 migration weight | Still deferred | 0 |
| Compressible records | Both paths chose same 7,697 B pack | 0 |
| Candidate leaves deliberately kept nonempty | Both paths declined | 0 |

No production patch: the demonstrated gain at the actual optimizer threshold is small, incurs writes, and a shipping change would also need to align the projected-placement model with the finalizer. The larger MA1783 forced potential is not a benefit to promise for this threshold. Receipts record elapsed times but small absolute work and host jitter do not support a latency claim.

Reproduce on disposable pinned source: `python3 generate.py zeros3.go`, gofmt, add the root test, and run `go test -short -v -count=1 -run '^TestMA1784ArchiveSmallPackLeafCredit$'` with **GOTMPDIR** on ext4.
