# MA1801: full online raw maintenance gains when staging really binds

Follow-up to the 7 MiB/99%-eligible null result in MA1800. Same 23 MiB source-byte cap, official Go source holdout and random control; vary the staging budget, current max-live gate, and compression. Online native maintenance writes, publishes, swaps the pack inventory and retires sources, then every resident object's signed 4 KiB reads are verified after reopen (1,176 total). Two order-rotated repeats.

| Policy and data | Stock result | Stage-aware raw result |
|---|---|---|
| 3 MiB stage, 99%, independent | Safe defer, no packs retired | 7.50 MB freed, 1.97 MB written |
| 3 MiB stage, 99%, source | Safe defer, no packs retired | 8.03 MB freed, 3.13 MB written |
| 7 MiB stage, 100%, independent | Safe defer, no packs retired | 15.00 MB freed, 3.94 MB written |
| 7 MiB stage, 100%, source | Safe defer, no packs retired | 9.90 MB freed, 4.41 MB written |
| 3 MiB stage, compression | Independent still defers; source succeeds | Exact same result; new forecast does not run |

Used the existing qualifying order; skipped selected sources that did not fit estimated raw staging while preserving the original hard native limit. Filesystem allocation is distinct from the staged file-length cap. No success claim for compression, relocation, or a broad threshold increase. The scoped local raw case needs independent qualification before it is a reusable standalone patch.

Reproduce: apply the MA1800 generator to disposable pinned DF79, gofmt, add this root test, set **LR596_CORPUS** and ext4 **GOTMPDIR**, then `go test -short -v -count=1 -run '^TestMA1801StageBudgetPlateau$'`.
