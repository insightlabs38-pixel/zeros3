# Reproduce DF37

Linux amd64, 4 vCPU, Go 1.27.0 (go.mod), ~2 GB scratch W. Unset ambient cloud credentials for every benchmark.

```sh
# correctness (also in the root suite)
go test -count=1 -run 'TestDF37' .
# dev lanes (DF31 synthetic family): incumbent = runner-off; ~10 min
ZEROS3_DF31_BENCH=1 ZEROS3_DF31_OUT=$W/dev.jsonl \
  ZEROS3_DF31_LANES='["online-quiet","runner-off","runner","online"]' \
  go test -count=1 -timeout 60m -run TestDF31BenchServiceContinuity .
# DF36 engine on the same lanes (only lanes it has): git worktree add --detach $W/base 690c264, then the
#   same command with ZEROS3_DF31_LANES='["online-quiet","exclusive","online"]' inside $W/base
# holdout (FROZEN.md): DF33 holdout panel
python3 -I testing-harnesses/deep-frontier/DF33/code/fetch_holdout.py $W/panel/hold
go test -c -o $W/hold.test .
for pool in h-npm,h-json,h-mix h-rnd; do for order in \
   '["runner-off","runner","exclusive","online-quiet"]' '["online-quiet","exclusive","runner","runner-off"]'; do
  env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY ZEROS3_DF31_BENCH=1 ZEROS3_DF31_OUT=$W/hold-$pool.jsonl \
    ZEROS3_DF37_CORPUS=$W/panel/hold ZEROS3_DF37_FAMILIES=h-ver,h-src ZEROS3_DF37_POOL=$pool \
    ZEROS3_DF31_LANES="$order" $W/hold.test -test.run '^TestDF31BenchServiceContinuity$' -test.timeout 120m
done; done
python3 -I testing-harnesses/deep-frontier/DF37/rules.py $W/hold-*.jsonl     # FROZEN.md R1-R6
python3 -I testing-harnesses/deep-frontier/DF37/summarize.py $W/dev.jsonl -v  # per-pass detail
# source maps after engine edits
python3 -I testing-harnesses/deep-frontier/DF33/code/tocfix.py zeros3.go <last rev with a valid map>
```
Knobs (bench only): `ZEROS3_DF37_INTERVAL` (runner interval, default 15s), `ZEROS3_DF31_MAX_PACKS`.
Qualification commands and receipts: `raw/qualification.txt`.
