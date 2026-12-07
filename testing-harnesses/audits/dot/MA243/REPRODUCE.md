# Reproduce MA243

Use [MA241](../MA241/REPRODUCE.md)'s exact packed preview plus all its source dependencies. Apply patches/layout-test.patch to the MA241 test harness (not the engine). Add this unit's ma243_budget_test.go and [LR154](../LR154/REPRODUCE.md)'s lr154_trace_test.go. Rename source copies without .txt. Use Go 1.27, GOMAXPROCS=2, GOGC=73, two pinned CPUs and ext4 TMPDIR.
```sh
go test -v -count=1 -run '^TestMA243BudgetedPhysical$' *.go > budget-physical.log
go test -race -v -count=1 -run '^TestMA243BudgetedPhysical$' *.go > budget-physical-race.log
python3 code/compare.py budget.csv budget-physical.log
```
Use budget.csv from LR154. Files, logical raw bytes and mapped ranges must match. st_blocks overhead and elapsed time vary with the system. Raw archive parts are indexed by SHA-256.
