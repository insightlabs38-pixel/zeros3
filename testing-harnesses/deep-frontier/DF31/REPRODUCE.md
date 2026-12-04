# Reproduce DF31

Linux amd64, Go 1.27.0. No external corpora or services.

```sh
go test -count=1 -run 'TestDF31' -v .                         # correctness tests (also in the root suite)
ZEROS3_DF31_BENCH=1 ZEROS3_DF31_OUT=$PWD/testing-harnesses/deep-frontier/DF31/raw/continuity.jsonl \
  go test -count=1 -timeout 28m -run TestDF31BenchServiceContinuity -v .   # lanes (~10 min)
# ZEROS3_DF31_LANES='["online-quiet","exclusive"]' selects lanes
python3 -I testing-harnesses/deep-frontier/DF31/summarize.py testing-harnesses/deep-frontier/DF31/raw/continuity.jsonl
testing-harnesses/deep-frontier/DF30/qualify.sh BIN OUTDIR 10 2      # root suite partitions, as DF30
```
