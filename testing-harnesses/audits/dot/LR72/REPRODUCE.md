# Reproduce LR72

Build the [MA119 preferred source](../MA119/REPRODUCE.md) on the documented DF43 revision. SHA-256 fe03f476df7ebbf69db9ffcba8e399d1832fdcd10800c65db04fea1a44207ca9. Local measurements used Go 1.27.0, Linux amd64. No acquired executable is executed.

Acquire official release DLLs per [LR67](../LR67/REPRODUCE.md), [LR70](../LR70/REPRODUCE.md) and [LR71](../LR71/REPRODUCE.md). Select and verify each downloaded file using raw/inputs.tsv. For controls, make paths sort with a Roslyn 4.12.0 DLL first and Linux x64 Net.Http 9.0.4 last (put them in numbered input directories, retaining basenames). Test input selection is MA116_INPUTS, a colon-separated list of paths or quoted globs. Use only the exact listed input group in each run.

Copy code/*_test.go and the qualified zeros3.go into a scratch directory. Initial results used the two original LR72 source files in commit 47750c8944f866aad70b6e066002f8064a992679; restore only bound72_test.go and pack72_test.go from that revision and omit stress72_test.go for that row. The final files contain all subsequent lanes; setting modes below is mandatory for matching cells.

Run go test -c -o lr72.test zeros3.go *_test.go; then ./lr72.test -test.v -test.run '^TestLR72Archive$' for each matrix row. Use LR72_MODES as the exact comma-separated mode list. Set LR72_CONTROLS=1 only for main and refined.

| Set | Modes |
| --- | --- |
| main | typed-4096,typed-8192,fixed-4096,payload-prior,typed-prior,weighted-prior,weighted-stock-atlas |
| refined | minfill,locked-prior,locked-with-stock |
| sweep | minfill-1024,minfill-1536,minfill-2560,minfill-3072,minfill-items,minfill-raw |
| holdout | typed-4096,typed-8192,fixed-4096,minfill-1024,minfill-1536,minfill,minfill-items,locked-prior |
| race | typed-4096,locked-prior,minfill |

Build the race row with go test -race -c and run both TestLR72Archive and TestLR72AnchorControls on the race input set. Run go vet zeros3.go *_test.go. Use python3 code/summary72.py main.log refined.log sweep.log holdout.log and code/pareto72.py with the same input order. Historic refined cells were executed from the pre-sweep source, with identical default 2 KiB floor and locked modes; elapsed time varies. Raw logs preserve mode and file hashes. Full read checks open real authenticated V1 packs, decode stored components, and compare original bytes.
