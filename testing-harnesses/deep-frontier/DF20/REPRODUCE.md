# Reproduce DF20

Linux amd64, Go 1.27.0 (`go.mod`), Python 3.11, `taskset`, root only for
the tmpfs of the disk-full lane. Recorded host: 4 vCPUs (Xeon 2.1 GHz,
SHA-NI), 15 GiB RAM, ext4-like 4 KiB blocks. Runs pin GOMAXPROCS 2 to a
fixed CPU pair. Every command below is wrapped by `run.py`, which appends a
receipt (command, env, revision, source hashes, wall, CPU, peak RSS,
PASS/FAIL/SKIP/TIMEOUT) to the named JSONL.

```sh
df=testing-harnesses/deep-frontier/DF20; w=/tmp/df20; mkdir -p $w/r
python3 -I $df/fetch.py $w/h                                   # dev + held-out, SHA-256 checked
python3 -I $df/fetch.py $w/h2 --set holdout --reverse          # second, reversed acquisition
go test -c -o $w/cand.test .
R="python3 $df/run.py"
```

Lifecycle (one policy per run; `ZEROS3_DF20_PLACE=full|incremental`):

```sh
for p in raw compress eager scoped settle settleraw deferred lazy; do
  ZEROS3_DF20_ROOT=$w/h ZEROS3_DF20_SET=dev ZEROS3_DF20_POLICY=$p ZEROS3_DF20_PLACE=full \
  ZEROS3_DF20_OUT=$w/r/screen.jsonl GOMAXPROCS=2 taskset -c 0,1 \
  $R $w/r/screen.receipts.jsonl $w/r/screen-$p.log -- $w/cand.test -test.run '^TestDF20Lifecycle$' -test.v -test.timeout 150m
done
# held-out (frozen): SET=holdout, policies scoped/settle x full/incremental, eager/deferred incremental,
# and ZEROS3_DF20_INTERRUPT=6:3000 for the interrupted eager run
python3 $df/summarize.py lifecycle $w/r/screen.jsonl      # totals per run and per phase class
python3 $df/summarize.py phases $w/r/screen.jsonl         # every phase row
python3 $df/verdict.py $w/r/confirm.jsonl $w/r/confirm-interrupt.jsonl $w/r/c3.jsonl
```

Foreground ingest and attribution:

```sh
for c in 1 4 16; do for s in small medium history repeat; do
  ZEROS3_DF20_ROOT=$w/h ZEROS3_DF20_SHAPE=$s ZEROS3_DF20_CLIENTS=$c ZEROS3_DF20_OUT=$w/r/ingest.jsonl \
  GOMAXPROCS=2 taskset -c 0,1 $R $w/r/ingest.receipts.jsonl $w/r/ingest-$s-c$c.log -- $w/cand.test -test.run '^TestDF20Ingest$' -test.v
done; done          # plus large with ZEROS3_DF20_PART_MIB=0 and 8 at 1 and 4 clients
ZEROS3_DF20_PROFILE=$w/medium.pprof ... $w/cand.test -test.run '^TestDF20Ingest$'
python3 $df/attribute.py $w/cand.test $w/medium.pprof
python3 $df/summarize.py ingest $w/r/ingest.jsonl
```

Multipart A/B (same binary; the no-reuse arm sets `ZEROS3_INGEST_ABLATE=nopartreuse`,
arms alternate order each repetition):

```sh
sh $df/mpab.sh mpab $w/cand.test 3 large:1:8 large:4:8 medium:1:8 medium:4:8
SET=holdout sh $df/mpab.sh c3 $w/cand.test 3 medium:1:8 medium:4:8
```

Disk full:

```sh
mkdir -p $w/full && mount -t tmpfs -o size=48m tmpfs $w/full
ZEROS3_DF20_FULL=$w/full/store ZEROS3_DF20_ROOT=$w/h ZEROS3_DF20_OUT=$w/r/diskfull.jsonl \
  $w/cand.test -test.run '^TestDF20DiskFull$' -test.v; umount $w/full
```

Unit, differential, race:

```sh
go test -count=1 -run 'TestDF20' .
go test -race -count=1 -run 'TestDF20|Multipart' .
```
