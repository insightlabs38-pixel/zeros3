# Reproduce DF40

From the repository root at the DF40 close commit (Go 1.27.0, standard library only, Linux):

```bash
scripts/validate.sh fast
```

```bash
Q_OUT=testing-harnesses/deep-frontier/DF40/raw/qual T1_TIMEOUT=40m Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify
```

```bash
T1_FRESH=1 Q_ACK=$PWD/testing-harnesses/deep-frontier/DF40/raw/ack-authority.tsv Q_OUT=testing-harnesses/deep-frontier/DF40/raw/authority scripts/validate.sh authority
```

Race lane over the changed paths (regexp in `raw/race/selection.txt`):

```bash
(cd testing-harnesses && go build -o /tmp/t1run ./harness/t1run) && /tmp/t1run -mode race -v -strict -run "$(cat testing-harnesses/deep-frontier/DF40/raw/race/selection.txt)" -summary /tmp/race.tsv
```

The pre-existing hook-lane race (`raw/fb03`), on any engine:

```bash
ZEROS3_G1_RETIRE_ALL=1 go test -count=60 -run '^TestFB03_ConcurrentSinksLinearizable$' .
```

```bash
python3 testing-harnesses/z4/c1/g1_ledger.py /tmp/g1.json --evidence testing-harnesses/deep-frontier/DF40/raw/authority/authority.json testing-harnesses/deep-frontier/DF40/raw/authority/authority-native.json  # gunzip the committed .json.gz first
```

Targeted DF40 checks (lifecycle, compatibility with DF39 and a pre-Features build, SIGKILL cuts, faults, backup):

```bash
go test -count=1 -run 'TestDF40' -v .
```

```bash
go test -count=1 -race -run 'TestDF40SealConcurrent|TestDF40SealRoundTrip|TestDF40CompactFrames' .
```

```bash
for f in FuzzDF40SealDesc FuzzDF40SealSegment FuzzDF40SealBlock; do go test -run '^$' -fuzz "^$f\$" -fuzztime 60s . || break; done
```

```bash
python3 testing-harnesses/deep-frontier/DF40/code/mutants.py
```

Cost map and B1 screen (build tag `df40cost`; corpora from `code/fetch_df40.py dev`):

```bash
DF40_SEAL=1 DF40_CORPUS=/path/to/corpus DF40_FAMILY=npmA DF40_STORE=/tmp/df40st DF40_OUT=/tmp/cost.jsonl go test -tags df40cost -run TestDF40Cost -count=1 .
```

Integrated A/B against DF39 (idle machine; holdout inputs from `code/fetch_df40.py OUT df40`):

```bash
testing-harnesses/deep-frontier/DF40/code/ab.sh /tmp/ab 3 "OUT/H40-npm|4040 OUT/H40-json|4040 synth:200000:192:4001|4040 synth:30000:2048:4002|4040"
```

```bash
python3 -I testing-harnesses/deep-frontier/DF40/code/rules.py /tmp/ab
```

Build and identity:

```bash
CGO_ENABLED=0 go build -trimpath -o /tmp/zeros3 zeros3.go && sha256sum /tmp/zeros3 zeros3.go
```

Rollback for a store: `zeros3 journal unseal -store DIR` (offline). New stores without DF40 record forms:
`ZEROS3_JOURNAL_SEAL=off ZEROS3_JOURNAL_COMPACT=off ZEROS3_MANIFEST_BINARY=off`.
