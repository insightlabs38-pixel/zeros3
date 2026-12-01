# Reproduce DF16

Linux, the pinned Go (1.27.0), a filesystem that reports allocation through
`stat` block counts (recorded: 4 KiB blocks, Linux amd64, 4 CPUs, 15 GiB
RAM). The long-window reference needs Python 3.13 with `zstandard` 0.25.0
in a virtual environment; the engine never uses it.

```sh
df=testing-harnesses/deep-frontier/DF16
work=/tmp/zeros3-df16
mkdir -p "$work"
python3 testing-harnesses/deep-frontier/DF12/fetch.py "$work/dev"
python3 testing-harnesses/deep-frontier/DF15/fetch.py "$work/df15"   # DF15 confirmation families = DF16 development data
python3 -I "$df/fetch.py" "$work/conf-a"
python3 -I "$df/fetch.py" "$work/conf-b" --reverse
python3 -m venv "$work/venv" && "$work/venv/bin/pip" install zstandard==0.25.0
go test -c -o "$work/df16.test" .
```

Research (no store; `ZEROS3_DF16_FAMILY` narrows, `ZEROS3_DF16_SPAN`,
`ZEROS3_DF16_PROGRAM`, `ZEROS3_DF16_SOURCES=all`, `ZEROS3_DF16_MULTI=1` and
`ZEROS3_DF16_K` set the ablations):

```sh
cd "$work"
ZEROS3_DF15_DIR=dev ./df16.test -test.run '^TestDF15AlignedDelta$' -test.v          # DF15 reproduction
ZEROS3_DF16_ROOT=. ./df16.test -test.v -test.run '^TestDF16(Anatomy|Select|Oracle|Program|Shared|CDCContext|Combined)$' -test.timeout 300m
mkdir -p progs && ZEROS3_DF16_ROOT=. ZEROS3_DF16_OUT=progs ./df16.test -test.run '^TestDF16Dump$'
venv/bin/python -I "$OLDPWD/$df/longwindow.py" . progs mdn-json=dev/mdn-5.5.0.json,dev/mdn-5.6.0.json,dev/mdn-5.7.0.json # … one spec per family
ZEROS3_DF16_ROOT=. ./df16.test -test.v -test.run '^TestDF16(FramingEquivalence|EncodeCost)$'
```

Native development (lanes: `delta[-dict|-dictw][-coding][-alt][-sN][-pN]`, N in KiB):

```sh
GOMAXPROCS=2 ZEROS3_DF8_BUILD_MINUTES=30 ZEROS3_DF16_ROOT=. ZEROS3_DF16_LANES=cdc,delta,delta-dict,delta-coding,delta-dict-coding,delta-dict-coding-alt \
  ./df16.test -test.v -test.run '^TestDF16NativeDevelopment$' -test.timeout 900m > native-dev.log
GOMAXPROCS=2 ZEROS3_DF8_BUILD_MINUTES=30 ZEROS3_DF16_ROOT=. ZEROS3_DF16_REPLAN=1 ZEROS3_DF16_LANES=delta,delta-dict-coding,delta-dictw-coding \
  ./df16.test -test.v -test.run '^TestDF16NativeDevelopment$' -test.timeout 900m > native-dev-replan.log
python3 "$OLDPWD/$df/summarize.py" native-dev*.log
```

Frozen confirmation, one acquisition at a time, nothing else running:

```sh
GOMAXPROCS=2 ZEROS3_DF16_COLD=1 ZEROS3_DF8_BUILD_MINUTES=30 ZEROS3_DF16_FIXTURES="$OLDPWD/$df/fixtures.tsv" ZEROS3_DF16_CONFIRM=conf-a ./df16.test -test.v -test.run '^TestDF16Confirmation$' -test.timeout 900m > conf-a.log
GOMAXPROCS=2 ZEROS3_DF16_COLD=1 ZEROS3_DF8_BUILD_MINUTES=30 ZEROS3_DF16_FIXTURES="$OLDPWD/$df/fixtures.tsv" ZEROS3_DF16_CONFIRM=conf-b ZEROS3_DF16_REVERSE=1 ./df16.test -test.v -test.run '^TestDF16Confirmation$' -test.timeout 900m > conf-b.log
GOMAXPROCS=2 ZEROS3_DF8_BUILD_MINUTES=30 ZEROS3_DF16_FIXTURES="$OLDPWD/$df/fixtures.tsv" ZEROS3_DF16_CONFIRM=conf-a ZEROS3_DF16_REPLAN=1 ./df16.test -test.v -test.run '^TestDF16Confirmation$' -test.timeout 900m > conf-a-replan.log
python3 "$OLDPWD/$df/summarize.py" conf-a.log conf-b.log conf-a-replan.log
```

Qualification:

```sh
go test -race -count=1 -run '^TestDF16(DefaultEnvelopeUnchanged|PrimedRoundTrip|PrimedRejectsCorruption|FeatureFence|NativePrimedLifecycle|TransferTierRepair)$' .
go test -count=1 -run '^$' -fuzz '^FuzzDF16Frame$' -fuzztime 120s .
go test -count=1 -timeout 60m -run '^(TestDF16|TestDF15|TestC12|TestB6|TestB5|TestB7|TestB9|TestC14|TestFB12|TestFB13|TestFB14|TestAuth)' .
```

Policy JSON: `delta_dict`, `delta_dict_window`, `delta_coding`,
`frame_program`, `frame_alt_span`, `frame_alt_program` (all off by
default). DF15's `framing.patch` is superseded by `frame_program`, whose
envelopes are byte-identical to the patched DF15 engine
(`raw/framing-equivalence.txt`).
