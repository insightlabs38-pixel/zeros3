# Reproduce DF23

Linux amd64, Go 1.27.0, Python 3.11+ (for the reference-codec controls:
`pip install zstandard brotli lz4`). Corpora stay outside Git.

```sh
w=/tmp/df23; mkdir -p $w
python3 -I testing-harnesses/deep-frontier/DF23/fetch.py $w/corpus      # 26 objects, SHA-256 checked
python3 -I testing-harnesses/deep-frontier/DF20/fetch.py $w/df20        # DF20 histories
go test -c -o $w/df23.test .
out=testing-harnesses/deep-frontier/DF23/raw
C="ZEROS3_DF23_CORPUS=$w/corpus ZEROS3_DF23_REV=$(git rev-parse --short HEAD)"
H="ZEROS3_DF22_CORPUS=$w/df20 ZEROS3_DF22_REV=$(git rev-parse --short HEAD)"

# Correctness (also in the root suite)
go test -count=1 -run '^TestDF23' .
go test -race -count=1 -run '^TestDF23|^TestDF22Remote' .
go test -run '^$' -fuzz '^FuzzDF23LZRCDecode$' -fuzztime 60s .
go test -run '^$' -fuzz '^FuzzDF23ReadIndex$' -fuzztime 60s .

# Reference codecs on fixed independent blocks
python3 -I testing-harnesses/deep-frontier/DF23/tools/refcodecs.py $w/corpus dev 4,16,64 > $out/refcodecs-dev.jsonl

# Native codecs, dictionaries and entropy attribution (dev, val; confirm last)
for set in dev val confirm; do
  env ZEROS3_DF23_BENCH=1 $C ZEROS3_DF23_SET=$set ZEROS3_DF23_BLOCKS=0,16,64 ZEROS3_DF23_OUT=$out/codecs.jsonl $w/df23.test -test.run TestDF23BenchCodecs -test.timeout 4h
done
env ZEROS3_DF23_BENCH=1 $C ZEROS3_DF23_SET=dev ZEROS3_DF23_OUT=$out/dict-dev.jsonl $w/df23.test -test.run TestDF23BenchDict
env ZEROS3_DF23_BENCH=1 $C ZEROS3_DF23_SET=dev ZEROS3_DF23_OUT=$out/entropy.jsonl $w/df23.test -test.run TestDF23BenchEntropy

# Cold encodings end to end (dev chooses the block size; holdout confirms)
env ZEROS3_DF23_COLD=1 $H ZEROS3_DF22_SET=dev ZEROS3_DF22_OUT=$out/cold-dev.jsonl \
  ZEROS3_DF23_ENCODINGS=raw-noindex,raw,deflate,lzrc14,lzrc15,lzrc16 ZEROS3_DF22_NETS=50:100 $w/df23.test -test.run TestDF23BenchCold -test.timeout 4h
env ZEROS3_DF23_COLD=1 $H ZEROS3_DF22_SET=holdout ZEROS3_DF22_OUT=$out/cold-holdout.jsonl \
  ZEROS3_DF23_ENCODINGS=raw-noindex,raw,deflate,lzrc16 ZEROS3_DF22_NETS=50:100,50:1000 $w/df23.test -test.run TestDF23BenchCold -test.timeout 4h

# Read-ahead: dev tuning, then the frozen policy on holdout
env ZEROS3_DF22_BENCH=1 $H ZEROS3_DF22_SET=holdout ZEROS3_DF22_OUT=$out/readahead-holdout.jsonl ZEROS3_DF22_CONFIGS=naive,default,adaptive \
  ZEROS3_DF22_NETS=1:1000,20:1000,50:1000,20:100,50:100 ZEROS3_DF22_OPS=whole,r1m,r64k ZEROS3_DF22_SAMPLES=100 $w/df23.test -test.run TestDF22BenchRemoteReads -test.timeout 4h

# Disk cache and concurrency
env ZEROS3_DF23_DISK=1 $H ZEROS3_DF22_SET=dev ZEROS3_DF22_OUT=$out/disk.jsonl ZEROS3_DF22_NETS=50:100 $w/df23.test -test.run TestDF23BenchDiskCache
env ZEROS3_DF23_CONC=1 $H ZEROS3_DF22_SET=dev ZEROS3_DF22_OUT=$out/conc.jsonl ZEROS3_DF22_NETS=20:1000 $w/df23.test -test.run TestDF23BenchConcurrent -test.timeout 4h

python3 -I testing-harnesses/deep-frontier/DF23/summarize.py $out/*.jsonl
```

Every receipt names its cell; a rerun skips cells already present, so an
interrupted run resumes. Benchmarks were run one at a time, never alongside
race, fuzz or suite runs.
