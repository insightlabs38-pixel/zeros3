# Reproduce MA17

Use Go 1.27.0 on Linux and four Go workers. Copy this artifact to a writable scratch directory; patches must be applied to a **detached disposable worktree** of 923d85ad260e35c603cdb0a66255267dc7682605. Never use the historical root of audit/dot as the engine.

```sh
PIN=923d85ad260e35c603cdb0a66255267dc7682605
mkdir -p synth
git -C /path/to/zeros3 show "$PIN:zeros3.go" > synth/zeros3.go
cp code/{benchcopies_test.go,ma17_test.go} synth/
(cd synth && go test -c -o ../ma17.test zeros3.go benchcopies_test.go ma17_test.go)
GOMAXPROCS=4 ./ma17.test -test.v -test.run '^TestMA17Equality$'
for pair in 0 1 2 3 4; do
  if [ "$((pair % 2))" = 0 ]; then order='base candidate'; else order='candidate base'; fi
  for variant in $order; do
    MA17_VARIANT="$variant" GOMAXPROCS=4 ./ma17.test -test.run '^$' -test.bench '^BenchmarkMA17$' -test.benchmem -test.benchtime=55ms > "bench.$pair.$variant"
  done
  if [ "$((pair % 2))" = 0 ]; then order='base dense'; else order='dense base'; fi
  for variant in $order; do
    lane="$variant"; if [ "$variant" = dense ]; then lane=candidate; fi
    MA17_VARIANT="$variant" GOMAXPROCS=4 ./ma17.test -test.run '^$' -test.bench '^BenchmarkMA17$/(topk|selection|layout)' -test.benchmem -test.benchtime=70ms > "tuned.$pair.$lane"
  done
done
python3 code/summarize.py bench.{0,1,2,3,4}.base
python3 code/summarize.py tuned.{0,1,2,3,4}.base
```

The historical first-screen top-k benchmark also included fixture-copy allocation; reproduction above excludes it in both runs. The tuned allocation receipts are authoritative. Copy code/probe_test.go as ma17_probe_test.go into a **fresh unmodified** source worktree, then run `GOMAXPROCS=4 go test -count=1 -v -run '^TestMA17RealProbe$' -benchtime=150ms .` for the native family. Run `bash code/qualify.sh /path/to/second/disposable-worktree "$(command -v go)"` for the same affected and race tests. The latter writes logs beside the script, applies the selected stack to the disposable worktree, and leaves it there for inspection.
