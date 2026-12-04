# Reproduce LR16

Use the qualified immutable DF33 pin `0905867a182544959692acbef8fc6bce9179aab8` (the DF33 close has the same engine) and Go 1.27.0. Copy `lab/lr16_test.go` next to its `zeros3.go` and `go.mod` in a disposable directory. No external target or storage is needed. The exact runtime-only alternative is `patches/proof-buffer.patch`; verify it with `git apply --check` on the pin. The lab alternatives are deliberately separate from it.

```sh
go test -run 'TestLR16' -v
go test -c -o lr16.test .
for p in 1 2 4; do
  GOMAXPROCS=$p ./lr16.test -test.run='^$' -test.bench=BenchmarkLR16Prefix -test.benchtime=4x -test.count=5 > "raw/prefix-p$p.log"
done
GOMAXPROCS=4 ./lr16.test -test.run='^$' -test.bench=BenchmarkLR16Open -test.benchtime=8x -test.count=3 >raw/native.log
GOMAXPROCS=4 ./lr16.test -test.run='^$' -test.bench=BenchmarkLR16Publish -test.benchtime=2x -test.count=3 >raw/publish.log
```

Build the patch in a second directory as `lr16-candidate.test`. Pair five alternating stock/candidate runs of the same targeted filter `BenchmarkLR16Open/group-.*/churn-.*/covered-(512|2048)/v4-true$` at 12 iterations each; name logs `raw/paired-N-stock.log` and `raw/paired-N-candidate.log`. Fixtures are independently built through the same real Store APIs; comparable time-dependent metadata need not be byte-identical across independently created stores. Exactness is compared within each fixed store. Run `python3 lab/summarize.py && python3 lab/gates.py` beside `raw/`.

The fixed-byte hash fixtures isolate local warm reads, not cold I/O. The native tests build real objects and checkpoint files with distinct paths or a 128-key overwrite cycle, compare actual object and retained history roots and journal ends, and use read-only reopen with maintenance disabled. The publishing timer excludes initial fixture/open but includes actual durable publication. Modeled break-even is for those warm checkpoints and a fixed journal, not a durability/performance guarantee or a policy to change defaults.
