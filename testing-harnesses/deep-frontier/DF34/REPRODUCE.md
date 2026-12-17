# DF34 reproduction

Host: 4 vCPU, 15 GiB, Go 1.27.0 (go.mod), Python 3.11+. W = scratch with ~3 GB free; network only for fetches.
Scripts in `code/` assume W=/tmp/claude-0/.../scratchpad/w (first line of each script); edit `W` to relocate.

```sh
D=testing-harnesses/deep-frontier/DF34
git show 4e8644d3:testing-harnesses/audits/F18/code/fetch_f18.py > $W/code/fetch_f18.py
for s in dev holdout holdout2; do python3 -I $W/code/fetch_f18.py $W/panel $s; done
python3 -I $D/code/fetch_df34.py $W/panel df34                      # fresh holdout (FROZEN.md)
# harness and engines: F18 ingest/read tests (copies in code/), DF33 close engine and the DF34 engine
cp $D/code/zeros3_f18_{ingest,read}_test.go . && go test -tags f18 -c -o $W/bin/f18.test . && rm zeros3_f18_*_test.go
git worktree add --detach $W/base 9fc3850 && (cd $W/base && CGO_ENABLED=0 go build -trimpath -o $W/bin/zeros3-base .)
CGO_ENABLED=0 go build -trimpath -o $W/bin/zeros3-df34 . && cp $W/bin/zeros3-df34 $W/bin/zeros3-n9
# screening (dev panels): hot lanes, then cold lanes with a cdc control
for s in dev holdout holdout2; do $D/code/lanes.sh $s $W/raw/n9.jsonl base:zeros3-base n9:zeros3-n9; done
for s in dev holdout; do $D/code/lanes.sh $s $W/raw/cold.jsonl "cdc:zeros3-n9:F18_NOOPT=1 DF34_COLD=1" \
  "base:zeros3-base:DF34_COLD=1" "n9:zeros3-n9:DF34_COLD=1"; done
python3 $D/code/summ.py $W/raw/n9.jsonl; python3 $D/code/attrib.py $D/raw
# exact-small reference
cp $D/code/zeros3_df34_oracle_test.go . && go test -tags df34bench -c -o $W/bin/o.test . && rm zeros3_df34_oracle_test.go
$D/code/oracle.sh
# frozen holdout
$D/code/holdout34.sh && python3 $D/code/summ.py $W/raw/holdout34.jsonl
```
Bytes, encodes, plan digests and read checks must reproduce exactly; CPU and wall vary by host.
Tests and qualification: `go test -count=1 -run '^TestDF34' .`, then the commands in `raw/qualification.txt`.
