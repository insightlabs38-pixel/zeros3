# Reproduce LR125
Apply the selected chain through MA187 and verify engine SHA-256
`cc7f7fb3c80591f436d33c6ee750ea7033bc3eaa911d6ae00de4de2ca9470c7f`.
Use Linux amd64 and the Go version recorded in raw/environment.txt. Only scratch
generated stores are read or written. Run shell commands from a fresh scratch dir;
set AUDIT to this report directory and ENGINE to the frozen MA187 engine source.

```bash
mkdir work
cp "$ENGINE" work/zeros3.go
cp "$AUDIT/code/go.mod.txt" work/go.mod
cp "$AUDIT/code/put_test.go.txt" work/put_test.go
cp "$AUDIT/code/lr125_test.go.txt" work/lr125_test.go
python3 "$AUDIT/code/experiment.py"
(cd work; GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false" go test -c -o ../inventory.test)
export LR125_ROOT="$PWD/fixture-4096x8" LR125_N=4096 LR125_ROWS=8
GOMAXPROCS=2 ./inventory.test -test.run '^TestLR125Build$'
LR125_DROP=0 LR125_REPS=9 LR125_MODES=0,-2,-3,-4,-1,128 GOMAXPROCS=2 \
  ./inventory.test -test.v -test.run '^TestLR125Run$' > paired.log
LR125_DROP=1 LR125_REPS=5 LR125_MODES=0,-2,-3,-4,-1,128 GOMAXPROCS=4 \
  ./inventory.test -test.v -test.run '^TestLR125Run$' > dropped.log
LR125_COUNT=1 LR125_REPS=1 LR125_MODES=0,-2,-3,-4,-1,16,64,128 GOMAXPROCS=4 \
  ./inventory.test -test.v -test.run '^TestLR125Run$' > topology.log
python3 "$AUDIT/code/summarize.py" paired.log dropped.log topology.log
```

Repeat with different new scratch paths and `LR125_N/LR125_ROWS=128/8`,
`1024/1`, and `128/1024`. For the CRC/parser experiment, run
`python3 "$AUDIT/code/batch.py"` after experiment.py, rebuild, and add modes -5
and -6. For the corpus variant, replace the test file with
`lr125_corpus_test.go.txt`, rebuild without batch.py, and set LR125_CORPUS to
the official [libarchive 3.8.1 release](https://github.com/libarchive/libarchive/releases/tag/v3.8.1)
tarball matching raw/corpus.sha256. The fixture uses 8 KiB copied windows with
unique deterministic prefixes. For the earlier warm tmpfs/control panel, use
the initial test file and run only the first script section (before the second
`s=p.read_text()`), which excludes optional modes and counters.
Never mix topology instrumentation with wall-clock tests.
