# Reproduce DF29

Linux amd64, Go 1.27.0, Python 3.11+, xz, about 3 GB of scratch. Corpora stay outside Git.

```sh
W=/tmp/df29; mkdir -p $W/bin $W/raw $W/c/yq; export W
# codec corpus (DF23 dev + val; confirm set held out), SHA-256 checked
python3 -I testing-harnesses/deep-frontier/DF23/fetch.py $W/corpus --set dev
python3 -I testing-harnesses/deep-frontier/DF23/fetch.py $W/corpus --set val
# delta corpus: DF25 panel (busybox.net was unreachable: bb-elf NOT RUN)
python3 -I testing-harnesses/deep-frontier/DF20/fetch.py $W/df20
for v in 4.44.1 4.44.2 4.44.3 4.44.5; do curl -fsSL -o $W/c/yq/yq-$v https://github.com/mikefarah/yq/releases/download/v$v/yq_linux_amd64; done
python3 -I testing-harnesses/deep-frontier/DF25/make_inputs.py $W/c $W/df20

# codec A/B: DF28 close engine vs this engine, both with the codec panel (its first version, 8fb8714)
git worktree add $W/base ffe3aa3 && git show 8fb8714:zeros3_df29_codec_test.go > $W/base/zeros3_df29_codec_test.go
(cd $W/base && go test -c -o $W/bin/base.test .)
go test -c -o $W/bin/final.test .
testing-harnesses/deep-frontier/DF29/ab.sh $W/bin/base.test $W/bin/final.test 3 1048576
DF29_DIR=$W/corpus DF29_OUT=$W/raw/block-decode.jsonl $W/bin/final.test -test.run TestDF29BlockDecodePanel

# delta-frame lanes (dev, then holdout), cold recode, summary
go build -o $W/zeros3 . && go test -c -tags df29bench,df25bench,b6bench,b5locality,b1rangeexperiment -o $W/p.test .
REPO=$PWD testing-harnesses/deep-frontier/DF29/lanes.sh ctl-rnd,mime-json,mime-tgz,mime-sqlite,ts-js,ts-tgz,grep-tar,grep-txz,yq-elf dev
REPO=$PWD testing-harnesses/deep-frontier/DF29/lanes.sh can-json,can-tgz,sed-tar,sed-txz,can-sqlite hold
python3 -I testing-harnesses/deep-frontier/DF29/summarize.py $W/raw/cold-dev.txt $W/raw/lanes-dev.jsonl

# replay panel: every delta version, each lane store (copy, no LOCK), e.g. yq archive
cp -a $W/fx/yq-elf/def-archive /tmp/rp && rm -f /tmp/rp/LOCK
DF29_REPLAY=/tmp/rp:$W/c/yq/yq-4.44.1,$W/c/yq/yq-4.44.2,$W/c/yq/yq-4.44.3 DF29_N=7 \
  DF29_OUT=$W/raw/replay-def-archive.jsonl $W/bin/final.test -test.run TestDF29ReplayPanel
python3 -I testing-harnesses/deep-frontier/DF29/replay_sum.py $W/raw/replay-
# per-frame gains of a DEFLATE-frame store: DF29_FRAMES=<store>:<files> ... -test.run TestDF29FrameGains
# signed GETs: ZEROS3_B6_FX=$W/fx ZEROS3_B6_CORPUS=$W/c ZEROS3_B5_COLD=1 ZEROS3_B6_LANES=d25-archive,def-archive $W/p.test -test.run '^TestDF29Signed$'

# correctness
go test -count=1 -run 'TestDF29|TestDF25|TestDF16|TestDF23' .
go test -run '^$' -fuzz '^FuzzDF29XDLZRC$' -fuzztime 60s .
```
