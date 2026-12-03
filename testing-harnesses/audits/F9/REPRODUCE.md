# F9 reproduce

Paths: `$SRC` a detached worktree at `6e2496619e7ff0a93f32c761176511223993fc01`, `$F9` this directory, `$C` the
input corpus, `$W` a scratch workspace, `$R` the receipts directory. Disposable stores only. Expected outputs are
the files under raw/ (byte counts are deterministic; timings are not).
raw/ keeps short family names: lanes_yq-elf.jsonl → yq_lanes.jsonl, lanes_ts-js.jsonl → tsjs_lanes.jsonl,
lanes_can-json.jsonl → can-json_lanes.jsonl; delta files use yq, tsjs, can-json and mime-json.

```bash
git worktree add --detach $SRC 6e2496619e7ff0a93f32c761176511223993fc01
cp $F9/code/zeros3_f9_*_test.go $SRC/            # build-tagged; invisible to normal builds
cd $SRC && go build -o $W/zeros3 . && go test -c -tags df25bench,b6bench,b5locality,b1rangeexperiment -o $W/p.test .
```

## Inputs

```bash
python3 -I $F9/code/fetch_panel.py $C $SRC/testing-harnesses/deep-frontier/DF23/corpus.tsv \
  $SRC/testing-harnesses/deep-frontier/DF25/panel.sha256     # panel, yq versions, TypeScript JS (df20/)
# caniuse 1.0.30001720/750/780/800 and mime-db 1.49-1.52: rows of DF20 fixtures.tsv, fetched with curl into $C/df20
sha256sum -c $F9/raw/inputs.sha256                          # run from $C
```

## Part A

```bash
cd $SRC
F9_CORPUS=$C F9_FILES=loghub-apache-2k.log,loghub-linux-2k.log,caniuse-1.0.30001800.json,sqlite3-3450000.c,zlib-1.3.1.tar,yq-4.44.1,rg-14.1.0,northwind.db,bert-tiny.bin,ripgrep-14.1.0.tar.gz,random-4m.bin \
  F9_OUT=$R/codec_go.jsonl go test -tags f9codec -run TestF9Codec -count=1 -timeout 0 .
python3 -I $F9/code/refcodecs_matched.py $C $R/codec_go.jsonl $R/codec_ref.jsonl
python3 -I $F9/code/table_a.py $R/codec_go.jsonl $R/codec_ref.jsonl $SRC/testing-harnesses/deep-frontier/DF23 $R/table_a.tsv $R/table_a.json
python3 -I $F9/code/lzma_config_probe.py $C $R/lzma_probe.jsonl northwind.db sqlite3-3450000.c yq-4.44.1 rg-14.1.0 caniuse-1.0.30001800.json zlib-1.3.1.tar loghub-linux-2k.log
python3 -I $F9/code/entropy_headroom.py $SRC/testing-harnesses/deep-frontier/DF23/raw/entropy.jsonl $R/entropy_headroom.tsv
# 256 KiB blocks (8 compressible objects), TypeScript pin
F9_CORPUS=$C F9_FILES=loghub-apache-2k.log,loghub-linux-2k.log,caniuse-1.0.30001800.json,sqlite3-3450000.c,zlib-1.3.1.tar,yq-4.44.1,rg-14.1.0,northwind.db \
  F9_VARIANTS=0 F9_BLOCK=262144 F9_OUT=$R/codec_go_256k.jsonl go test -tags f9codec -run TestF9Codec -count=1 -timeout 0 .
F9_CORPUS=$C/df20 F9_FILES=typescript-5.9.3.js F9_VARIANTS=0 F9_OUT=$R/codec_go_ts593.jsonl go test -tags f9codec -run TestF9Codec -count=1 -timeout 0 .
# encoder experiments: second detached worktree $EXP at the same SHA
cd $EXP && git apply $F9/code/experiments/lzrc_litrep0.diff && cp $F9/code/zeros3_f9_codec_test.go . && patch -p0 zeros3_f9_codec_test.go < $F9/code/experiments/codec_harness_litrep0.diff
F9_CORPUS=$C F9_FILES=<panel> F9_VARIANTS=0 F9_OUT=$R/codec_lr0.jsonl go test -tags f9codec -run TestF9Codec -count=1 -timeout 0 .
# price refresh probe: set lzrcPriceEvery = 256 in $EXP/zeros3.go, run northwind.db,sqlite3-3450000.c,yq-4.44.1 -> codec_price256.jsonl
```

## Part B

```bash
cd $W && export ZEROS3_B6_FX=$W/fx ZEROS3_B6_CORPUS=$C
FAM=yq-elf   # also ts-js, can-json, mime-json (code/run_tsjs.sh, code/run_json.sh do the whole chain)
ZEROS3_B6_FAMILIES=$FAM ./p.test -test.run '^TestDF25Build$'
ZEROS3_B6_FAMILIES=$FAM ZEROS3_B6_OUT=$R/lanes_$FAM.jsonl ZEROS3_B6_LANES=cdc,ex-archive,def-archive ./p.test -test.run '^TestDF25Lanes$'
for d in fx/$FAM/*; do Z=$W/zeros3 bash $SRC/testing-harnesses/deep-frontier/DF25/cold.sh $d $W/cold/$FAM-$(basename $d); done
for RB in 32 128; do for d in fx/$FAM/cdc fx/$FAM/def-archive; do RB=$RB Z=$W/zeros3 bash $F9/code/cold_rb.sh $d $W/cold128/$FAM-$(basename $d)-$RB; done; done
cd $SRC && for L in def-archive ex-archive; do cp -a $W/cold/$FAM-$L $W/insp-$L && rm -f $W/insp-$L/LOCK
  F9_STORE=$W/insp-$L F9_VERSIONS=<comma-separated version files> F9_OUT=$R/delta_${FAM}_$L.jsonl F9_DUMP=$W/dump-$L \
  go test -tags f9delta -run TestF9Delta -count=1 .; done
python3 -I $F9/code/delta_oracle.py <version dir> $R/delta_${FAM}_def-archive.jsonl $W/dump-def-archive $R/delta_oracle_${FAM}_def-archive.jsonl
# windowed codec on the engine's yq pairs, and forced at 1 MiB in the lanes
Y=$C/yq; F9_PAIRS=$Y/yq-4.44.5:$Y/yq-4.44.2,$Y/yq-4.44.2:$Y/yq-4.44.1,$Y/yq-4.44.2:$Y/yq-4.44.3 F9_OUT=$R/wpair_yq.jsonl go test -tags f9wpair -run TestF9WPair -count=1 .
go test -c -tags df25bench,b6bench,b5locality,b1rangeexperiment,f9win -o $W/pw.test .
cd $W && ZEROS3_B6_FX=$W/fxw ZEROS3_B6_FAMILIES=yq-elf ./pw.test -test.run '^TestDF25Build$' && \
  ZEROS3_B6_FX=$W/fxw ZEROS3_B6_FAMILIES=yq-elf ZEROS3_B6_OUT=$R/yq_lanes_win.jsonl ZEROS3_B6_LANES=ex-archive,def-archive F9_WINDOW_MIN=1048576 ./pw.test -test.run '^TestF9WindowedLanes$'
```

## Part C

```bash
cd $SRC && go test -c -tags df25bench,b6bench,b5locality,b1rangeexperiment,f9canon -o $W/pc.test .
cd $W && ZEROS3_B6_FAMILIES=ts-tgz ./pc.test -test.run '^TestDF25Build$'
ZEROS3_B6_FX=$W/fx F9_FAMILY=ts-tgz F9_WORK=$W/cwork F9_OUT=$R/canon_ts-tgz.jsonl F9_POLICIES=def-archive,st-archive \
  ./pc.test -test.run '^TestF9Canon$' -test.v -test.timeout 0
```
