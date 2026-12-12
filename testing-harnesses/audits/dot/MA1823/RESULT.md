# MA1823: reuse worker scratch for the final raw verification read

DF79 + clean MA1815, test-only. The offline hot/raw replacement's final safety gate already reads each required chunk, verifies header and digest, then immediately discards its returned bytes. Give each worker a reusable buffer only for those raw records. The earlier staging read keeps owned buffers, and the final replacement hash/digest check is not skipped. Three rotated pairs for 768 real 64 KiB packed records with 576 live, for independent and Go-source-derived data.

| Source | Allocated bytes, original → scratch | Median allocations | Median wall time |
|---|---:|---:|---:|
| Independent | 88.72→47.44 MB (−47%) | 5,804→5,235 | 128→124 ms |
| Go-source-derived | 88.71→46.39 MB (−48%) | 5,794→5,226 | 172→126 ms |

Two worker buffers instead of allocating per read in the discarded-data phase. All twelve passes copied exactly 576 records and wrote 37,787,984 replacement bytes. All 36 signed reopen ranges matched. Wall time for source had an incumbent outlier; the large allocation reduction was consistent, not a peak-RSS claim. Independent race/reopen and scope qualification follows (MA1826).

Reproduce after MA1815 + this generator on disposable pinned DF79, gofmt, add the root test, set exact LR596 corpus and ext4 **GOTMPDIR**, and run `go test -short -v -count=1 -run '^TestMA1823RawRetirementVerificationScratch$'`.
