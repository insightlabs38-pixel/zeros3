# Reproduce MA20

Use Bash, Linux amd64 and Go 1.27.0 from writable scratch. The audit branch contains the original historical root; it is not the tested engine.

```sh
ROOT=/path/to/zeros3
PIN=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
mkdir -p bench
git -C "$ROOT" show "$PIN:zeros3.go" > bench/zeros3.go
cp code/{ma20_test.go,benchcopies_test.go} bench/
(cd bench && go test -c -o ../ma20.test zeros3.go ma20_test.go benchcopies_test.go)
./ma20.test -test.v -test.run '^TestMA20Equality$'
for i in {0..4}; do
  if (( i%2 )); then order="candidate base"; else order="base candidate"; fi
  for v in $order;do
    MA20_VARIANT=$v ./ma20.test -test.run '^$' -test.bench '^BenchmarkMA20$' -test.benchmem -test.benchtime=65ms > "bench.$i.$v"
  done
done
python3 code/summarize.py bench.{0,1,2,3,4}.base
mkdir -p receipts
bash code/qualify.sh /path/to/disposable-pin-worktree "$(command -v go)" "$PWD/patches" "$PWD/receipts"
```

The final helper applies the seven selected engine patches and their two test companion patches only to the disposable worktree. Build-index timing remains in the comparison as an alternative and is not applied. These are focused and race-enabled qualification runs, not the complete repository suite.

After standalone MA20 qualification, pass that MA20-patched worktree, Go binary, the parent Dot audit directory (containing MA17, MA18 and MA19), and the receipts directory to code/cumulative.sh for the composition lane.
