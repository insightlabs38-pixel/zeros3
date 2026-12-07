# Reproduce LR154

Use the same exact MA237 source and Go toolchain as [LR153](../LR153/REPRODUCE.md). Copy .go.txt files without .txt.
```sh
go test -v -count=1 -run '^TestLR154NativeLayoutTrace$' zeros3.go lr153_data_test.go lr154_trace_test.go > native.log
python3 code/budget.py lr148-trace.log lr153-native.log native.log > budget.csv
python3 code/gate.py budget.csv
```
First two trace inputs are from LR148 and LR153 receipts. Compare to the archived CSV and gate log. The fixture names and rules are frozen in code and code/frozen.md. Verify split raw archive SHA-256 before assembling.
