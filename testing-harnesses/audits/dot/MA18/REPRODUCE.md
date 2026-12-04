# Reproduce MA18

Use Linux amd64, Bash and Go 1.27.0. Copy this evidence to a scratch directory, and use an untouched detached worktree of the pinned engine rather than the historical source on audit/dot.

```sh
export GOMAXPROCS=4
PIN=923d85ad260e35c603cdb0a66255267dc7682605
mkdir -p bench
git -C /path/to/zeros3 show "$PIN:zeros3.go" > bench/zeros3.go
cp code/{ma18_test.go,benchcopies_test.go} bench/
(cd bench && go test -c -o ../ma18.test zeros3.go ma18_test.go benchcopies_test.go)
./ma18.test -test.v -test.run '^TestMA18Equivalence$'
for i in {0..4}; do
  if (( i%2 )); then order="candidate base"; else order="base candidate"; fi
  for v in $order; do
    MA18_VARIANT=$v ./ma18.test -test.run '^$' -test.bench '^BenchmarkMA18$' -test.benchmem -test.benchtime=70ms > "bench.$i.$v"
  done
done
python3 code/summarize.py bench.{0,1,2,3,4}.base
bash code/qualify.sh /path/to/disposable-worktree "$(command -v go)" "$PWD/patches"
```

The helper applies the seven published patches only to the indicated disposable checkout and writes the base, stack and race logs beside the helper. The final microbench source uses the tuned thresholds; initial raw swap/move receipts reflect independently saved screen alternatives. Other receipts use the same implementation in both rounds.

Following the selected-stack qualification, run code/qualify-cumulative.sh with that same worktree as argument one, Go path as argument two, and the sibling MA17/patches directory as argument three to reproduce the composition checks. It is intentionally a separate lane from standalone MA18 qualification.
