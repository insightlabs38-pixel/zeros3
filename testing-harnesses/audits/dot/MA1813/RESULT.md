# MA1813: preserve pack boundaries without copying candidate slices

The allocation profile MA1809 attributed ~7.4 MiB to rebuilding existing ordered candidate records in `planPackBatches`. Use read-only views with capped capacity instead, keeping order, target split, minimum/tail merging and deferred candidates exactly the same. Sixty direct boundary combinations match and preserve the original input.

Native repack of 32,768 physical records in two survivor shapes; for 50% dead the small target also forces several output packs. Three paired repeats per shape; exact source retirement, copy counts, replacement bytes and all 36 signed ranges match.
- 5% dead: median allocated 104.99→97.61 MB, roughly 7%.
- 50% dead: median allocated 57.21→54.34 MB, roughly 5%.

No reliable throughput claim. Other all-caller qualification (loose compaction and tier rewrites included) is tracked separately. Test-only generator on pinned DF79, then gofmt and `go test -short -v -count=1 -run '^TestMA1813'` with ext4 **GOTMPDIR**.
