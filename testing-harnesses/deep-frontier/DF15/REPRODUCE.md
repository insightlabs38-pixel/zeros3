# Reproduce DF15

Use Linux, the pinned Go and a filesystem that reports allocation through
stat block counts (recorded: 4 KiB blocks, Linux amd64, 4 CPUs, 15 GiB).
The oracle needs Python 3.13 with `highspy` 1.16.0 and `numpy` in a
virtual environment; the engine itself never uses them.

```sh
df=testing-harnesses/deep-frontier/DF15
work=/tmp/zeros3-df15
mkdir -p "$work"
python3 testing-harnesses/deep-frontier/DF12/fetch.py "$work/dev"
python3 "$df/fetch.py" "$work/a"
python3 "$df/fetch.py" "$work/b" --reverse
python3 -m venv "$work/venv" && "$work/venv/bin/pip" install highspy==1.16.0 numpy
git apply "$df/framing.patch"   # program-budget lanes only; revert with git apply -R
go test -tags df15framing -c -o "$work/df15.test" .
```

The rejected program-budget rule exists only with `framing.patch` and
`-tags df15framing`; without them the `*-program64` lanes and
`TestDF15FrameProgram*` skip or are not built.

Development measurements (no store, then native lanes):

```sh
cd "$work"
ZEROS3_DF15_DIR=dev ./df15.test -test.v -test.run '^TestDF15(Decomposition|AlignedDelta|FramePlans|ContextModel|RetentionGranularity)$' -test.timeout 120m
mkdir -p cat sol syn solsyn
ZEROS3_DF15_DIR=dev ZEROS3_DF15_OUT=cat ./df15.test -test.v -test.run '^TestDF15Catalog$' -test.timeout 60m
ZEROS3_DF15_OUT=syn ./df15.test -test.v -test.run '^TestDF15SyntheticCatalog$'
venv/bin/python "$OLDPWD/$df/oracle.py" --selftest
venv/bin/python "$OLDPWD/$df/oracle.py" --ref 36 --solutions sol --time-limit 1800 cat/*.json
venv/bin/python "$OLDPWD/$df/oracle.py" --ref 36 --solutions solsyn --time-limit 900 syn/*.json
GOMAXPROCS=2 ZEROS3_DF15_CATALOGS=cat ZEROS3_DF15_SOLUTIONS=sol ./df15.test -test.v -test.run '^TestDF15OracleNative$' -test.timeout 120m
GOMAXPROCS=2 ZEROS3_DF15_DIR=dev ./df15.test -test.v -test.run '^TestDF15NativeDevelopment$' -test.timeout 180m
python3 -I "$OLDPWD/$df/handoff.py" dev '{"mdn-json":["mdn-5.5.0.json","mdn-5.6.0.json","mdn-5.7.0.json"]}'
```

The catalogs written for 256 KiB windows record `ref` as −48 from a
first marginal-member computation; the oracle runs override it with the
measured 36 B (`--ref 36`). Current builds write 36.

Frozen confirmation, one acquisition each, nothing else running:

```sh
GOMAXPROCS=2 ZEROS3_DF15_CONFIRM=a ./df15.test -test.v -test.run '^TestDF15Confirmation$' -test.timeout 600m > a.log
GOMAXPROCS=2 ZEROS3_DF15_CONFIRM=b ZEROS3_DF15_REVERSE=1 ./df15.test -test.v -test.run '^TestDF15Confirmation$' -test.timeout 600m > b.log
python3 "$OLDPWD/$df/summarize.py" a.log b.log
```

Focused qualification:

```sh
go test -tags df15framing -race -count=1 -v -run '^(TestDF15FrameProgram|TestC12FastReencodeMatchesAndPublishes|TestDF15GearMatchesNative)' .
go test -tags df15framing -count=1 -run '^$' -fuzz '^FuzzDF15FrameProgram$' -fuzztime 120s .
go test -tags df15framing -count=1 -timeout 40m -run '^(TestDF15|TestC12|TestB6|TestB5|TestB7|TestB9|TestC14|TestFB12|TestFB13|TestFB14|TestAuth)' .
go build -o "$work/zeros3" zeros3.go
```

With the patch, `AuthPolicy.FrameProgram` (JSON `frame_program`) enables
program-budget delta frames; zero keeps the default framing.
