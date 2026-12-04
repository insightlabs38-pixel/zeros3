# DF33 reproduction

Host: 4 vCPU, 15 GiB, Go 1.27.0 (go.mod). W = a scratch directory with ~2 GB free. Network only for the fetch.

```sh
# panels (public registries; every wire file is checked against its published digest)
python3 -I testing-harnesses/deep-frontier/DF33/code/fetch_f15.py $W/panel/f15        # dev (F15 panel)
python3 -I testing-harnesses/deep-frontier/DF33/code/fetch_holdout.py $W/panel/hold   # holdout (FROZEN.md)
# mixD: jsonA + npmA + binA in one store (dev); appended to $W/panel/f15/manifest.tsv as family mixD, kind C

# harness binaries: DF33 engine and the incumbent (195bb29) with the same harness file
go test -tags df33bench -c -o $W/p.test .
git worktree add --detach $W/wt-base 195bb29 && cp zeros3_df33_panel_test.go $W/wt-base/
(cd $W/wt-base && go test -tags df33bench -c -o $W/p-base.test .)

# one lane: DF33_VARIANT is only a label; DF33_REMOTE=1 adds the offload lane (DF22 shaper, 20 ms, 200 Mbit/s)
DF33_REMOTE=1 DF33_CORPUS=$W/panel/hold DF33_FX=$W/fx-hold DF33_SCRATCH=$W/lane DF33_OUT=$W/holdout.jsonl \
  DF33_VARIANT=df33 $W/p.test -test.run '^TestDF33Panel$' -test.timeout 0 -test.v
# alternate incumbent/df33 twice (code/runvar.sh), then
python3 -I testing-harnesses/deep-frontier/DF33/code/compare.py $W/holdout.jsonl incumbent df33

# B3 instrument (second dictionary per pack)
go test -tags df33bench,df33oracle -c -o $W/o.test .
DF33_CORPUS=$W/panel/f15 DF33_FAMILIES=jsonA,npmA,binA,npmB,jsonB,can-json,mixD $W/o.test -test.run '^TestDF33MultiOracle$' -test.v

# old-reader fixtures, then the previous binary (go build at 195bb29) on them
DF33_OLDREADER_DIR=$W/old $W/p.test -test.run '^TestDF33OldReaderFixtures$'
$W/z-base verify -store $W/old/small -deep   # must pass
$W/z-base verify -store $W/old/big -deep     # must refuse: unknown store feature packndict2
```

Source maps after engine edits: `python3 -I testing-harnesses/deep-frontier/DF33/code/tocfix.py zeros3.go <rev with a
valid map>`, then `go run ./harness/toc_check -file ../zeros3.go` from testing-harnesses.
Qualification commands and results: `raw/qualification.txt`.
