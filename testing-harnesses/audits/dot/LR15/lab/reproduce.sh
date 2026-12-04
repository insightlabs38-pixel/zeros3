#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1")
go=$(realpath "$2")
scratch=$(realpath -m "$3")
archives=$(realpath "$4")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
mkdir -p "$scratch"
cd "$scratch"
cp "$here"/* "$here/../FROZEN.md" "$here/../FOLLOWUP.md" .
export GOCACHE="$PWD/cache"
"$go" version | grep -q ' go1.27.0 '
git -C "$repo" show "$pin:zeros3.go" >base.go.txt
mkdir -p input
printf '%s\n' 'd010c109cee94d80efe681eab46bdea491ac906bf46583c32e9f0dbb0bd1a594  go-1.tar.gz' '83094915698a9c24f93d1ffda3f17804a4024d3b65eabf681e77a62b35137208  kube-1.tar.gz' '1513925a9f255ef0793dbf2f78bb4533c9f184bdd0ad19763fd7f47a400a7c55  python-1.tar.gz' > archives.sha256
(cd "$archives";sha256sum -c "$scratch/archives.sha256")
for i in go kube python;do
  python3 corpus.py "$archives/$i-1.tar.gz" "input/$i.jsonl"
done
sha256sum -c freeze.sha256
sha256sum -c followup.sha256
sha256sum -c corpus.sha256
bash run.sh "$go" build
bash run.sh "$go" screen
bash run.sh "$go" holdout
python3 summary.py holdout raw/holdout-{matrix,epoch,disk}.log
LR15_PHASE=holdout GOMAXPROCS=4 ./lr15.test -test.v -test.run '^TestLR15DecodeReuse$' -test.timeout=5m >raw/followup.log
python3 summary.py followup raw/followup.log
bash run.sh "$go" race
bash attrib.sh "$go"
python3 epoch_cost.py holdout-epoch.tsv >epoch-cost.tsv
