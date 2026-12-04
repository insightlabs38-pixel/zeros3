# Reproduce LR10

Use Linux, Go 1.27.0, Bash and Python 3. Copy this directory to writable scratch. The repo below is for reading the pinned source, not for applying code to a live development branch. The archives are public source trees or the tested ZeroS3 tree; the test reader examines tar member names and does not extract paths.

```sh
ROOT=/path/to/zeros3
PIN=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
git -C "$ROOT" show "$PIN:zeros3.go" > base.go.txt
printf '1bcf2c86335c546006a95e2db044c9c12505aa8360fb940c9c9bef6db7b324c0  base.go.txt\n' | sha256sum -c -
(cd lab && sha256sum -c freeze.sha256)
mkdir -p input
while read -r name link; do curl -fsSL "$link" -o "input/$name.tar.gz"; done < corpus.tsv
git -C "$ROOT" archive --format=tar.gz --prefix=repo/ "$PIN" > input/dev-2.tar.gz
sha256sum -c corpus.sha256
python3 lab/prep.py base.go.txt zeros3.go
gofmt -w zeros3.go
cp lab/{lr10_test.go,timer_test.go} .
go test -c -o lr10.test zeros3.go lr10_test.go timer_test.go
./lr10.test -test.v -test.run '^TestLR10(Boundary|Study)$' > holdout.log
./lr10.test -test.v -test.run '^TestLR10Timers$' > timers.log
python3 lab/summarize.py holdout.log
```

For signed trials, use a fresh disposable local worktree at $PIN. Copy the generated zeros3.go plus lab/lr10_test.go and lab/signed_test.go (the latter as lr10_signed_test.go) there, and run the checked-in root tests below. The repository's helper creates an in-process loopback server and uses locally generated test credentials. Do not substitute an external endpoint.

```sh
GOMAXPROCS=4 go test -count=1 -run '^TestLR10(Signed|Boundary)$' -timeout=5m -v . > signed.log
```

Run lab/qualify.sh with the same disposable research checkout and the Go binary path as positional arguments for the forced-arm native scheduler and race checks. The helper adds a test-only environment selector in that source tree after performance measurements. No production default is changed by the published research directory. Exact proof/state receipts should match, but measured wall and request timings are host-dependent.
