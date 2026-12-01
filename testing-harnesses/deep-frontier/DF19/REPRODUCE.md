# Reproduce DF19

Linux amd64, Go 1.27.0 (`go.mod`), Python 3.11, `taskset`. Recorded host:
4 vCPUs (Xeon 2.1 GHz, SHA-NI, AVX-512), 15 GiB RAM, ext4-like 4 KiB blocks.
All load runs pin to a fixed CPU set and set GOMAXPROCS to its size.

```sh
df=testing-harnesses/deep-frontier/DF19
w=/tmp/df19 && mkdir -p $w
python3 -I testing-harnesses/deep-frontier/DF12/fetch.py $w/dev      # mdn, m4, busybox
python3 -I testing-harnesses/deep-frontier/DF15/fetch.py $w/df15     # grep, sqlite, emoji, rfc, pythia
python3 -I $df/fetch.py $w/ho && python3 -I $df/fetch.py $w/ho-b --reverse   # held-out, twice
go test -c -o $w/cand.test .                                          # candidate
git worktree add --detach $w/base-src abb44c5 && cp zeros3_df19_linux_test.go $w/base-src/
(cd $w/base-src && go test -c -o $w/base.test .)                      # baseline engine, same harness
```

Stores (each written once; load runs serve private copies):

```sh
for lane in cdc cdc-z cdc-blk delta; do
  GOMAXPROCS=2 ZEROS3_DF19_ROOT=$w ZEROS3_DF19_BUILD=$w/store-$lane ZEROS3_DF19_LANE=$lane \
    python3 $df/run.py $w/receipts.jsonl $w/build-$lane.log -- $w/cand.test -test.run '^TestDF19Build$' -test.v -test.timeout 90m
done
for lane in cdc-z delta; do
  GOMAXPROCS=1 ZEROS3_DF19_CORPUS=holdout ZEROS3_DF19_ROOT=$w ZEROS3_DF19_BUILD=$w/ho-store-$lane ZEROS3_DF19_LANE=$lane \
    python3 $df/run.py $w/receipts.jsonl $w/ho-build-$lane.log -- $w/cand.test -test.run '^TestDF19Build$' -test.v -test.timeout 90m
done
```

Screening, studies and confirmation (arms with an engine switch are
two-line wrapper scripts, e.g. `ZEROS3_READ_YIELD_KIB=256 exec cand.test "$@"`):

```sh
m="python3 $df/matrix.py"
$m $w/m-screen screen --root $w --store cdc=$w/store-cdc --store cdcz=$w/store-cdc-z --store cdcblk=$w/store-cdc-blk \
   --arm base=$w/base.test --arm inflate=$w/cand.test --cpus 0,1 --procs 2
$m $w/m-delta screen --root $w --store delta=$w/store-delta --arm base=$w/base.test --arm cand=$w/cand.test --cpus 2,3 --procs 2
$m $w/m-yield fair  --root $w --store cdcz=$w/store-cdc-z --store delta=$w/store-delta --arm noyield=... --arm yield=... --cpus 0,1
$m $w/m-cache cache --root $w --store cdcz=$w/store-cdc-z --store delta=$w/store-delta --arm cc0=... --arm cc32=... --arm cc256=... --cpus 0,1
$m $w/m-pipe  pipe  --root $w --store cdcz=$w/store-cdc-z --store delta=$w/store-delta --arm serial=$w/cand.test --arm pipe2=... --cpus 0,1
$m $w/m-p4    fair  --root $w --store cdcz=$w/store-cdc-z --store delta=$w/store-delta --arm base=$w/base.test --arm frozen=$w/cand.test --cpus 0-3 --procs 4
export ZEROS3_DF19_CORPUS=holdout
$m $w/m-confirm-r1 confirm --root $w --store cdcz=$w/ho-store-cdc-z --store delta=$w/ho-store-delta --arm base=$w/base.test --arm frozen=$w/cand.test --cpus 0,1 --procs 2
$m $w/m-confirm-r2 confirm --root $w --store cdcz=$w/ho-store-cdc-z --store delta=$w/ho-store-delta --arm frozen=$w/cand.test --arm base=$w/base.test --cpus 0,1 --procs 2
python3 $df/verdict.py $w/m-confirm-r1/rows.jsonl $w/m-confirm-r2/rows.jsonl
python3 $df/summarize.py $w/m-screen/rows.jsonl --arms base,inflate --cls r4k
```

Decoder checks and the record benchmark:

```sh
go test -count=1 -run 'TestDF19Inflate|TestDF19YieldExactConcurrent' .
go test -race -count=1 -run 'TestDF19Inflate|TestDF19YieldExactConcurrent' .
GOMAXPROCS=1 go test -run XXX -fuzz FuzzDF19Inflate -fuzztime 5m -parallel 1 .
GOMAXPROCS=1 ZEROS3_DF19_PACKS=$w/store-cdc-z go test -count=1 -run TestDF19InflateStoreRecords -v .
```

One profile: add `ZEROS3_DF19_PROFILE=<dir>` (and `ZEROS3_DF19_TRACE=1`) to a
single `TestDF19Load` run, then `go tool pprof -top <binary> <dir>/cpu.pprof`.

Source fingerprints (SHA-256 prefixes of `zeros3.go`): baseline `283f03d2`
(abb44c5); screening inflater-only arm `0338104044`; first delta screen
candidate `6f562f2c` (inflater + yield on); frozen candidate `6e067a57`
(ada05b7; a fresh build of ada05b7 is byte-identical to the frozen binary).
Each receipt records the repository hashes present when it ran; the
baseline binaries were built from abb44c5's engine with the harness of the
same date (Load code identical to the committed harness; the confirmation
baseline was rebuilt with the committed harness `aca733a5`).
