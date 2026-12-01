# Reproduce DF17

Linux amd64, Go 1.27.0 (`go.mod`), a filesystem reporting allocation in
4 KiB blocks (recorded: 4 CPUs, 15 GiB RAM, Python 3.11, SQLite 3.45.1).
Every run below is wrapped in `run.py`, which appends the exact command,
environment, revision, wall/CPU seconds, peak RSS and PASS/FAIL/TIMEOUT
to `raw/receipts.jsonl`.

```sh
df=testing-harnesses/deep-frontier/DF17
work=/tmp/zeros3-df17 && mkdir -p "$work"
python3 -I testing-harnesses/deep-frontier/DF12/fetch.py "$work/dev"
python3 -I testing-harnesses/deep-frontier/DF15/fetch.py "$work/df15"   # emoji-*.db: rebuild with DF15 build_emoji_db (local SQLite)
go test -c -o "$work/df17.test" .
run() { python3 "$OLDPWD/$df/run.py" receipts.jsonl "$@"; }
cd "$work"
```

A. Calibration from archived receipts (no engine run):

```sh
python3 -I $df/calibrate.py $df/raw/calibration.tsv <the 22 logs in raw/calibration.tsv.inputs>
python3 -I $df/calib_report.py $df/raw/calibration.tsv
```

B/C. Development: frontier (weight sweep, oracle, store), native lifecycle,
replanning and the store lifecycle:

```sh
GOMAXPROCS=2 ZEROS3_DF17_ROOT=. ZEROS3_DF17_READ_SWEEP=1 run frontier-dev3.log -- ./df17.test -test.run '^TestDF17Frontier$' -test.v
GOMAXPROCS=1 ZEROS3_DF17_ROOT=. ZEROS3_DF17_STORE=1 ZEROS3_DF17_FAMILY=mdn-json,m4-tar,busybox,emoji-json,grep-tar,sqlite-so,emoji-db,rfc-docs \
  run frontier-store2.log -- ./df17.test -test.run '^TestDF17Frontier$' -test.v
GOMAXPROCS=2 ZEROS3_DF8_BUILD_MINUTES=30 ZEROS3_DF17_COLD=1 ZEROS3_DF17_ROOT=. ZEROS3_DF17_LANES=cdc,oldest,forbid,w0.5,w1 \
  run native-dev.log -- ./df17.test -test.run '^TestDF17Native$' -test.v -test.timeout 600m
GOMAXPROCS=1 ZEROS3_DF8_BUILD_MINUTES=30 ZEROS3_DF17_REPLAN=1 ZEROS3_DF17_ROOT=. ZEROS3_DF17_LANES=oldest,forbid,w0.5,w1 \
  run native-dev-replan.log -- ./df17.test -test.run '^TestDF17Native$' -test.v -test.timeout 600m
GOMAXPROCS=2 ZEROS3_DF8_BUILD_MINUTES=30 ZEROS3_DF17_ROOT=. ZEROS3_DF17_FAMILY=mdn-json,m4-tar,busybox,emoji-json,grep-tar,sqlite-so,emoji-db,rfc-docs \
  run store-dev.log -- ./df17.test -test.run '^TestDF17Store$' -test.v -test.timeout 600m
```

Frozen confirmation ([FROZEN.md](FROZEN.md)), one run at a time:

```sh
python3 -I $df/fetch.py conf-a > $df/raw/fetch-a.tsv
python3 -I $df/fetch.py conf-b --reverse --expect $df/raw/fetch-a.tsv > $df/raw/fetch-b-verified.tsv
H="ZEROS3_DF17_FIXTURES=$OLDPWD/$df/fixtures.tsv ZEROS3_DF8_BUILD_MINUTES=30 GOMAXPROCS=2"
S=ZEROS3_DF17_FAMILY=caniuse-json,typescript-js,sed-tar,libcurl-so,caniuse-db,gzip-tar,mime-json
env $H ZEROS3_DF17_COLD=1 ZEROS3_DF17_CONFIRM=conf-a run conf-a.log -- ./df17.test -test.run '^TestDF17Native$' -test.v -test.timeout 900m
env $H ZEROS3_DF17_REPLAN=1 ZEROS3_DF17_CONFIRM=conf-a ZEROS3_DF17_LANES=oldest,forbid,w0.5,w1 run conf-a-replan.log -- ./df17.test -test.run '^TestDF17Native$' -test.v
env $H ZEROS3_DF17_CONFIRM=conf-a $S run conf-a-store.log -- ./df17.test -test.run '^TestDF17Store$' -test.v
env $H ZEROS3_DF17_CONFIRM=conf-a ZEROS3_DF17_READ_SWEEP=1 run conf-a-frontier.log -- ./df17.test -test.run '^TestDF17Frontier$' -test.v
env $H ZEROS3_DF17_CONFIRM=conf-a ZEROS3_DF17_STORE=1 $S run conf-a-frontier-store.log -- ./df17.test -test.run '^TestDF17Frontier$' -test.v
env $H ZEROS3_DF17_COLD=1 ZEROS3_DF17_CONFIRM=conf-a run conf-a2.log -- ./df17.test -test.run '^TestDF17Native$' -test.v -test.timeout 900m   # amendment
env $H ZEROS3_DF17_CONFIRM=conf-b ZEROS3_DF17_REVERSE=1 $S run conf-b-store.log -- ./df17.test -test.run '^TestDF17Store$' -test.v
env $H ZEROS3_DF17_COLD=1 ZEROS3_DF17_CONFIRM=conf-b ZEROS3_DF17_REVERSE=1 run conf-b.log -- ./df17.test -test.run '^TestDF17Native$' -test.v -test.timeout 900m
python3 -I $df/summarize.py native A.tsv conf-a.log conf-a-store.log
python3 -I $df/summarize.py native A2.tsv conf-a2.log conf-a-store.log
python3 -I $df/summarize.py native B.tsv conf-b.log conf-b-store.log
python3 -I $df/verdict.py A.tsv B.tsv; python3 -I $df/verdict.py A2.tsv B.tsv
```

Engine tests (fast, part of `go test`):

```sh
go test -race -count=1 -run '^TestDF17(SurvivorFamilies|SurvivorShadow|ReadMemoExact|DefaultPlanUnchanged)$' .
go test -count=1 -timeout 60m -run '^(TestDF17|TestDF16|TestDF15|TestC12|TestB6|TestB5|TestB7|TestB9|TestC14|TestFB12|TestFB13|TestFB14|TestAuth)' .
```

Policy JSON: `survivor_weight` (0 = off, the default), `survivor_keep`.
Every optimizer report carries `survivor_bytes`, `survivors` and
`survivor_pinned` for each state.
