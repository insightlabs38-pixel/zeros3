#!/bin/bash
# Usage: bash MA40/code/run.sh /path/to/repo /empty/scratch /LR28/verified/fixtures
set -euo pipefail
unit=$(cd "$(dirname "$0")/.." && pwd)
repo=$(realpath "${1:?repo}")
out=$(realpath -m "${2:?empty scratch}")
fixtures=$(realpath "${3:?verified LR28 fixtures}")
test ! -e "$out"
mkdir -p "$out"/{variants/stock,variants/range,variants/replay-scratch,fixtures,raw,tmp,code}
cp "$unit"/code/* "$out/code/"
cd "$out"
export GOMAXPROCS=3 TMPDIR="$out/tmp" LR28_FIXTURES="$out/fixtures"
pin=7a97e801e273c9a56317590a25b14cfd5549bb70
git -C "$repo" archive "$pin" -- go.mod zeros3.go | tar -xf - -C variants/stock
(
 cd variants/stock
 echo '0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9  zeros3.go' | sha256sum -c
 patch -s -p1 --fuzz=0 <"$unit/../LR28/patches/core-composition.patch"
 echo '6bb68baa5d7a9a66cad3898a4f10c76ec5b539c6cf19e413bc98d66c0dbe545a  zeros3.go' | sha256sum -c
)
cp "$unit/../LR28/code/parse_test.go" variants/stock/lr28_parse_test.go
for f in "$fixtures/"*; do ln -s "$f" "fixtures/${f##*/}"; done
tar -cf fixtures/http-fast.tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -C "$(go env GOROOT)/src/net" http
cp fixtures/{http-fast,http-dense}.tar
zstd -T1 -q -f -1 --check fixtures/http-fast.tar -o fixtures/http-fast.tar.zst
zstd -T1 -q -f -16 --check fixtures/http-dense.tar -o fixtures/http-dense.tar.zst
sha256sum fixtures/http* >raw/holdout.sha256
go version >>raw/holdout.sha256
zstd --version >>raw/holdout.sha256
for v in eager compact seq writer known combined; do
 mkdir "variants/$v"
 python3 code/variants.py variants/stock/zeros3.go "$v" "variants/$v/zeros3.go"
 gofmt -w "variants/$v/zeros3.go"
 cp variants/stock/{go.mod,lr28_parse_test.go} "variants/$v/"
done
python3 code/range_variant.py variants/stock/zeros3.go variants/range/zeros3.go
python3 code/replay_variant.py variants/stock/zeros3.go variants/replay-scratch/zeros3.go
gofmt -w variants/{range,replay-scratch}/zeros3.go
sha256sum variants/*/zeros3.go >raw/variant-source.sha256
bash code/build.sh
bash code/score.sh
bash code/range_score.sh
bash code/replay_scratch_score.sh
python3 code/summarize.py raw raw eager compact seq writer known combined range replay-scratch
python3 code/collect.py raw raw
for i in 1 2 3; do
 for v in stock seq; do
  "variants/$v/$v.test" -test.run '^TestMA40RawTailHeap$' -test.v >"raw/tail-$i-$v.log"
 done
done
