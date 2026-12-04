# Reproduce LR9

Linux, Go 1.27.0, Python 3; work from a disposable copy of this LR9 folder. Supply a checkout with the DF32 pin in its history. All file bytes are verified before use.

```sh
set -eu
ROOT=/path/to/zeros3
PIN=923d85ad260e35c603cdb0a66255267dc7682605
git -C "$ROOT" show "$PIN:zeros3.go" > base.go.txt
printf '1bcf2c86335c546006a95e2db044c9c12505aa8360fb940c9c9bef6db7b324c0  base.go.txt\n' | sha256sum -c -
(cd lab && sha256sum -c freeze.sha256)
mkdir -p input
while read -r name url; do curl -fsSL "$url" -o "input/$name.tar.gz"; done < corpus.tsv
git -C "$ROOT" archive --format=tar.gz --prefix=repo/ "$PIN" > input/dev-2.tar.gz
sha256sum -c corpus.sha256
python3 lab/prepare.py base.go.txt zeros3.go
gofmt -w zeros3.go
cp lab/*_test.go .
go test -c -o lr9.test zeros3.go lr9_test.go attribution_test.go
LR9_REPS=12 LR9_WORKERS=4 GOMAXPROCS=4 ./lr9.test -test.v -test.run '^TestLR9(Order|Failures|Study)$' > pairs4.log
LR9_REPS=8 LR9_WORKERS=2 GOMAXPROCS=2 ./lr9.test -test.v -test.run '^TestLR9(Order|Failures|Study)$' > pairs2.log
GOMAXPROCS=1 ./lr9.test -test.v -test.run '^TestLR9Oracle$' > oracle.log
GOMAXPROCS=4 go test -race -count=2 -run '^TestLR9(Order|Failures)$' -v zeros3.go lr9_test.go
python3 lab/summarize.py pairs4.log
python3 lab/summarize.py pairs2.log
python3 lab/oracle_summary.py oracle.log
```

Pack hashes should match; timings will not. Keep heavyweight background work out of the timing run. The published two-worker sensitivity overlapped an attribution compile near its end and is not used for selection. The measured-cost oracle is simulated dispatch from isolated encoder times and excludes source I/O and writer overlap.
