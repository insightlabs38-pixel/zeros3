# Reproduce DF22

Linux amd64, Go 1.27.0 (`go.mod`), Python 3.11+. Recorded host: 4 vCPUs,
ext4. Generated stores stay in temporary directories; the authentic corpus
stays outside Git.

```sh
w=/tmp/df22; mkdir -p $w
python3 -I testing-harnesses/deep-frontier/DF20/fetch.py $w/corpus   # 40 objects, SHA-256 checked
go test -c -o $w/df22.test .
out=testing-harnesses/deep-frontier/DF22/raw
B="ZEROS3_DF22_BENCH=1 ZEROS3_DF22_REV=$(git rev-parse --short HEAD)"

# Correctness (also part of the root suite)
go test -count=1 -run '^TestDF22Remote' .
go test -race -count=1 -run '^TestDF22Remote' .

# Open: stubs versus the naive remote-index control
env $B ZEROS3_DF22_OUT=$out/open.jsonl ZEROS3_DF22_OPEN_PACKS=400 $w/df22.test -test.run TestDF22BenchOpen -test.v

# Read pilot and sweep (synthetic history, 20 ms / 100 Mbit/s)
env $B ZEROS3_DF22_OUT=$out/sweep.jsonl ZEROS3_DF22_SAMPLES=100 \
  ZEROS3_DF22_CONFIGS=default,gap0,gap64k,gap1m,page16k,page256k,fanout2,fanout16,ahead4m \
  ZEROS3_DF22_NETS=20:100 $w/df22.test -test.run TestDF22BenchRemoteReads -test.v -test.timeout 3h

# Read matrix: authentic dev histories, then held-out confirmation
env $B ZEROS3_DF22_OUT=$out/reads.jsonl ZEROS3_DF22_CORPUS=$w/corpus ZEROS3_DF22_SET=dev \
  ZEROS3_DF22_CONFIGS=naive,cache,default ZEROS3_DF22_NETS=0:0,20:100,50:100 \
  $w/df22.test -test.run TestDF22BenchRemoteReads -test.v -test.timeout 3h
env $B ZEROS3_DF22_OUT=$out/reads.jsonl ZEROS3_DF22_CORPUS=$w/corpus ZEROS3_DF22_SET=holdout \
  ZEROS3_DF22_CONFIGS=naive,default ZEROS3_DF22_NETS=50:100 \
  $w/df22.test -test.run TestDF22BenchRemoteReads -test.v -test.timeout 3h

# Remote object sizing and pruning
env $B ZEROS3_DF22_OUT=$out/sizing.jsonl ZEROS3_DF22_CORPUS=$w/corpus ZEROS3_DF22_SET=dev $w/df22.test -test.run TestDF22BenchSizing -test.v
env $B ZEROS3_DF22_OUT=$out/sizing.jsonl ZEROS3_DF22_CORPUS=$w/corpus ZEROS3_DF22_SET=holdout $w/df22.test -test.run TestDF22BenchSizing -test.v

# Replication lanes under RTT
env $B ZEROS3_DF22_OUT=$out/repl.jsonl $w/df22.test -test.run TestDF22BenchReplication -test.v -test.timeout 3h

python3 -I testing-harnesses/deep-frontier/DF22/summarize.py $out/*.jsonl
```

Every receipt line names its cell; a rerun skips cells already present, so
an interrupted run resumes. Delete a file to measure again.
