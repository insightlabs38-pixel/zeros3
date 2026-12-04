# Reproduce MA19

Use Go 1.27.0, Bash and Linux amd64 in writable scratch. Do not apply these patches to the historical engine at the root of audit/dot or to a live checkout.

```sh
ROOT=/path/to/zeros3
PIN=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
mkdir -p bench
git -C "$ROOT" show "$PIN:zeros3.go" > bench/zeros3.go
cp code/{ma19_test.go,benchcopies_test.go} bench/
(cd bench && go test -c -o ../ma19.test zeros3.go ma19_test.go benchcopies_test.go)
./ma19.test -test.v -test.run '^TestMA19Equality$'
for i in {0..4}; do
  if (( i%2 )); then order="candidate base"; else order="base candidate"; fi
  for v in $order; do
    MA19_VARIANT=$v ./ma19.test -test.run '^$' -test.bench '^BenchmarkMA19$' -test.benchmem -test.benchtime=55ms > "bench.$i.$v"
  done
done
python3 code/summarize.py bench.{0,1,2,3,4}.base
mkdir -p receipts
bash code/qualify.sh /path/to/disposable-worktree "$(command -v go)" "$PWD/patches" "$PWD/receipts"
```

The published benchmark helper includes the final policy variant and the exact rejected fill arm. The initial policy timing can be reproduced by replacing the final helper's extracted resolver with the one in alternatives/policy-screen.patch. The final seven patches are applied only in the disposable worktree for affected and race runs. These are not the full repository suite.

After standalone MA19 qualification, pass that same MA19-patched worktree, Go binary, the parent Dot audit directory (containing MA17 and MA18), and the receipts directory to code/cumulative.sh to qualify the three units together.
