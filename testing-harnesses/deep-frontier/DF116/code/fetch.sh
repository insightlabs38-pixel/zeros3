#!/bin/bash
# fetch.sh: DF116 corpora into $DATA (default /home/user/df116data) with lab manifests (key, version, -, -, -, path).
set -eu
D=${DATA:-/home/user/df116data}; mkdir -p $D/pythia $D/heldout $D/mix; cd $D
g(){ [ -s "$3" ] || curl -sSfL --retry 4 -o "$3" "https://huggingface.co/$1/resolve/$2/model.safetensors"; }
for s in 140000 141000 142000 143000; do g EleutherAI/pythia-14m step$s pythia/p14m-step$s.safetensors; done
for s in 141000 142000 143000; do g EleutherAI/pythia-31m step$s heldout/p31-step$s.safetensors; done
for s in 142000 143000; do g EleutherAI/pythia-70m-deduped step$s heldout/p70d-step$s.safetensors; done
m(){ # m NAME KEYPREFIX PERKEY FILES...: one key (versions in order) or one key per file
  n=$1; k=$2; per=$3; shift 3; : > $n.tsv; i=0
  for f in "$@"; do if [ $per = 1 ]; then printf '%s/model.safetensors\t%d\t-\t-\t-\t%s\n' $k $i $D/$f; else
    printf '%s/%s/model.safetensors\t0\t-\t-\t-\t%s\n' $k $(basename $f .safetensors) $D/$f; fi >> $n.tsv; i=$((i+1)); done; }
m d-pythia pythia 1 pythia/p14m-step14{0,1,2,3}000.safetensors; m d-pythiax pythia 0 pythia/p14m-step14{0,1,2,3}000.safetensors
m h-p31 p31 1 heldout/p31-step14{1,2,3}000.safetensors; m h-p31x p31 0 heldout/p31-step14{1,2,3}000.safetensors
m h-p70 p70 1 heldout/p70d-step14{2,3}000.safetensors; m h-p70x p70 0 heldout/p70d-step14{2,3}000.safetensors
# c-rand: generated control; c-mix: authentic local binaries and sources (host-dependent; listed in raw/builds/c-mix.*)
head -c 20000000 /dev/urandom > rand1.bin; head -c 20000000 /dev/urandom > rand2.bin
printf 'r/a.bin\t0\t-\t-\t-\t%s\nr/a.bin\t1\t-\t-\t-\t%s\n' $D/rand1.bin $D/rand2.bin > c-rand.tsv
GR=$(go env GOROOT); tar cf mix/src-runtime.tar -C $GR/src runtime; tar cf mix/src-net.tar -C $GR/src net
cp $GR/pkg/tool/linux_amd64/compile $GR/pkg/tool/linux_amd64/link $GR/bin/go mix/
ls -S /usr/lib/x86_64-linux-gnu/*.so* | head -4 | xargs -I{} cp -L {} mix/
: > c-mix.tsv; for f in mix/*; do printf 'mix/%s\t0\t-\t-\t-\t%s\n' $(basename $f) $D/$f >> c-mix.tsv; done
# Parquet controls: DF113's fetcher (DF113_UNTIL=2026-12-01T00:00:00Z) for d-blogs, d-posts, d-papers.
