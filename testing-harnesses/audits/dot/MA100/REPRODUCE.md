# MA100 reproduction
Use closed DF41 `0b19341d42fc7d41d35b5f1b88e9794040a7d427` (zeros3.go SHA-256 `7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187`), Go 1.27.0 on Linux amd64. Work from disposable copies. The engine stays unchanged on the Dot branch.
 
Repository fixtures are the two `testing-harnesses/z3/dexz3/testdata/fixture-api*.dex` and three `testing-harnesses/z3/clrz3/testdata/fixture-*.dll` from DF41. Download the other three data archives without executing them and verify raw/holdout-sha256.txt. Read just the listed member of each ZIP-format archive:
 
| Upstream release | Archive endpoint | Extracted member |
|---|---|---|
| [Loop Habit Tracker 2.3.2](https://f-droid.org/en/packages/org.isoron.uhabits/) | https://f-droid.org/repo/org.isoron.uhabits_20302.apk | classes.dex |
| [Json.NET 13.0.3](https://www.nuget.org/packages/Newtonsoft.Json/13.0.3) | https://api.nuget.org/v3-flatcontainer/newtonsoft.json/13.0.3/newtonsoft.json.13.0.3.nupkg | lib/netstandard2.0/Newtonsoft.Json.dll |
| [System.Collections.Immutable 8.0.0](https://www.nuget.org/packages/System.Collections.Immutable/8.0.0) | https://api.nuget.org/v3-flatcontainer/system.collections.immutable/8.0.0/system.collections.immutable.8.0.0.nupkg | lib/netstandard2.0/System.Collections.Immutable.dll |
 
    C=/absolute/path/to/MA100/code
    python "$C/oracle.py" /path/to/unmodified/zeros3.go stock_test.go
    gofmt -w stock_test.go
    cp "$C"/*_test.go .
    export MA100_MANAGED='/df41/testing-harnesses/z3/dexz3/testdata/*.dex:/df41/testing-harnesses/z3/clrz3/testdata/*.dll:/holdout/*.dex:/holdout/*.dll'
    go test -v -run '^TestMA100' zeros3.go ma100_test.go class100_test.go native100_test.go stock_test.go
    go test -run '^$' -fuzz '^FuzzMA100ReferenceAndComponents$' -parallel 2 -fuzztime=22s zeros3.go ma100_test.go class100_test.go native100_test.go stock_test.go
    go test -c -o ma100.test zeros3.go ma100_test.go class100_test.go native100_test.go stock_test.go
    taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 ./ma100.test -test.run '^$' -test.bench '^BenchmarkMA100(NativeManaged|Class|Prefix|Components)$' -test.benchmem -test.benchtime=80ms
 
Record independent processes in alternating baseline/candidate order. `variants.py <base> <output> <flags>` generates the mechanism controls, then gofmt. For existing qualification use the pinned root test suite and native z4 testdata. `stream-proof.py` compares separate native fixture stdout receipts with exact hash sequence, summarized in raw/native-wire.tsv. Actual reconstructed bytes are compared in Go.

Ablations: use `python variants.py base.go out.go pair`, `fast`, `split pack`, `members`, or `classsort`; the measured composition uses `pair bucket class split pack members`. `run-isolated.sh` is an optional source-extraction benchmark helper, not a full-engine test. It expects disposable sibling directories with those variants plus `oracle/` holding the Go test sources.
