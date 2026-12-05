# Reproduce

Needs Go 1.27, Python 3, curl and about 1 GB of scratch disk. Nothing here writes to a development branch.

```
# 1. pristine engine and the F21 applier/reader, in a disposable worktree
git worktree add --detach /tmp/f21src a87a40f288f58495b4ec8049522ff31cd2fb4d43
cp testing-harnesses/audits/F21/code/zeros3_f21_test.go /tmp/f21src/
mkdir -p ROOT/bin ROOT/raw ROOT/wire
(cd /tmp/f21src && go build -o ROOT/bin/zeros3 . && go test -tags f21 -c -o ROOT/bin/f21.test .)
# 2. arrivals from registry publish times (F20's metadata cache), packuments, tarballs
python3 -I code/arrivals.py ../F20/raw/lines/_times ROOT/raw/arrivals.tsv     # or copy raw/arrivals.tsv
for p in react express typescript protobufjs axios; do curl -fsSL -o ROOT/wire/$p.json https://registry.npmjs.org/$p; done
python3 -I code/fetch_f21.py ROOT        # checks sha512 integrity; compare ROOT/raw/members.tsv with raw/members.tsv.gz
# 3. lanes, evaluation, cross-check
python3 -I code/run_step1.py ROOT ROOT/raw/step1.jsonl 3
python3 -I code/step1_eval.py ROOT/raw/step1.jsonl ROOT/raw/arrivals.tsv OUTDIR
python3 -I code/lzma_bound.py ROOT OUTDIR/lzma.tsv 4
```

The F21 run used F20's `zeros3-df39` binary (sha256 933a249bd22f9da20b63798b1157a582915951b73a68be9576c58eb7982a6963,
built from a87a40f without -trimpath); a rebuild elsewhere has another digest and identical behaviour.
`run_step1.py` resumes: arrivals already recorded with ok=true are skipped. Exploratory pricing sensitivity:
`F21_OPT_ARGS="-profile archive" F21_TAG=-archive python3 -I code/run_step1.py ROOT OUT.jsonl 3`.
Allocation figures carry about 8 KiB of run-to-run noise per store (two express smoke runs).
