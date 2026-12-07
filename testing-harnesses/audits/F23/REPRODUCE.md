# F23 reproduce

Needs: Linux, Go (the repository's go.mod says go 1.27.0; the go command downloads it), Python 3, curl,
bc, gzip. No network beyond the Go toolchain download; every endpoint is loopback. Scratch space ~2 GB.
Never run the engine binary with no arguments (it starts a default serve on :9000).

## 1. Binaries (one build per revision)
```
git worktree add --detach /tmp/f23-inc 3ab035dd3ea4498716bac3b1bdce51359120dfa5
(cd /tmp/f23-inc && go build -o $HOME/bin/zeros3 .)                      # INC
git worktree add --detach /tmp/f23-cand 3ab035dd3ea4498716bac3b1bdce51359120dfa5
cd /tmp/f23-cand && git apply $F23/patches/F23-P1-scan-windows.diff $F23/patches/F23-P2-deep-lookahead.diff \
  $F23/patches/F23-P3-pipelined-offload.diff && cp $F23/patches/zeros3_f23_scan_test.go .
sed -i 's/^var remoteOffloadAhead = 0$/var remoteOffloadAhead = 1/' zeros3.go   # CAND as confirmed
go build -o $HOME/bin/zeros3-f23p3a1 .
(cd $F23/code/netproxy && go build -o $HOME/bin/netproxy .)
(cd $F23/code/loadgen && go build -o $HOME/bin/loadgen .)
```
`$F23` is this directory. Binary hashes differ by build path (no -trimpath); RECONCILIATION.md lists ours.

## 2. Inputs
```
python3 -I $F23/code/data/mkset.py dev     /scratch/sets/dev      # Go tool binaries/tars + seeded random
python3 -I $F23/code/data/mkdev2.py /scratch/sets/dev /scratch/sets/dev2   # needs Go 1.27.0 GOROOT
python3 -I $F23/code/data/mkset.py holdout /scratch/sets/holdout  # host libraries, perl tars, seed 2399
```
Compare with raw/inputs/*.jsonl and raw/holdout/manifest.jsonl (SHA-256 per object). Host-library families
depend on the host image; a different image is a different holdout.

## 3. Dev screen (store, lifecycle lanes, verify variants, foreground, replication)
```
export W=/scratch/t0 ZBIN=$HOME/bin/zeros3
source $F23/code/f23lib.sh; stray_guard && start_backend && start_proxy
bash $F23/code/setup_store.sh /scratch/sets/dev          # cold LZRC packs, offload, DF38 manage
bash $F23/code/screen1.sh r80 80 100 100                  # INC lifecycle lanes (label r80); also r20 20 1000 1000
ZBIN=$HOME/bin/zeros3-f23p3 bash $F23/code/screen1.sh p80 80 100 100   # patched (label p80)
SET=/scratch/sets/dev bash $F23/code/fg.sh r80 80 100 100 # foreground lanes; also r20 20 1000 1000
SET=/scratch/sets/dev bash $F23/code/repl.sh r80 80 100 100
python3 -I $F23/code/mkmap.py $F23/raw > NETWORK_MAP.tsv
```

## 4. Holdout confirmation (frozen in HOLDOUT.md)
```
export W=/scratch/h1 SET=/scratch/sets/holdout; source $F23/code/f23lib.sh; stray_guard && start_backend && start_proxy
ZBIN=$HOME/bin/zeros3 bash $F23/code/setup_store.sh $SET
bash $F23/code/conf.sh $F23/code/conf.plan > $W/conf.log
python3 -I $F23/code/conf_eval.py $W/conf > RESULTS.tsv
```

## 5. Calibration and dependency lane
```
bash $F23/code/calib.sh           # raw/calib/CALIBRATION.tsv
bash $F23/code/dl.sh              # raw/dl/*: delta family, cold, offloaded, read at r80
```

## 6. Engine tests (patched worktree)
```
go test -run 'TestF23|TestDF22Remote|TestDF31Offload' -count=1 .
go test -race -run 'TestF23|TestDF22Remote' -count=1 .
go vet . && gofmt -l .
```
Receipts: raw/tests/. Qualification lanes (root-qualify, authority, authority-race) are listed in
DECISIONS.md and were NOT RUN.
