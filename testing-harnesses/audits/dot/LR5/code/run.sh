#!/usr/bin/env bash
set -euo pipefail
repo=$1; go=$2; scratch=$3
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
goroot=$("$go" env GOROOT)
export GOMAXPROCS=4 LR5_CORPUS="$scratch/corpus"
mkdir -p "$LR5_CORPUS" "$scratch/bin" "$scratch/raw"
git -C "$repo" show "$pin:zeros3.go" > "$LR5_CORPUS/zeros3.go"
git -C "$repo" show "$pin:testing-harnesses/competitive/c1/native.c" > "$LR5_CORPUS/testdata.dev.c"
git -C "$repo" show "$pin:testdata/p7/rocksdb_lz4_small.sst" > "$LR5_CORPUS/fixed.sst"
cp "$goroot/src/net/http/server.go" "$LR5_CORPUS/net.http.server.go"
cp "$goroot/lib/time/zoneinfo.zip" "$LR5_CORPUS/tz.zoneinfo.zip"
ln -s "$goroot/bin/go" "$LR5_CORPUS/go.tool.elf"
(cd "$LR5_CORPUS"; sha256sum *) > "$scratch/raw/corpus.txt"
for v in base depth8 long8 long16; do
 w="$scratch/lr5-$v"
 git -C "$repo" worktree add --detach "$w" "$pin"
 (
  cd "$w"
  p="$here/../patches/$v.patch"
  if [[ $v == base ]]; then p="$here/../patches/common-ma6.patch"; fi
  git apply --check "$p"; git apply "$p"
  sha256sum zeros3.go
  cp "$here/lr5_match_test.go" .
  "$go" test -c -o "$scratch/bin/lr5-$v.test"
  "$scratch/bin/lr5-$v.test" -test.v -test.run '^(TestLR5NativeMatchMatrix|TestDF29EncoderBlocksIndependent|TestDF29ParallelBlockDecode)$'
 ) > "$scratch/raw/qual-$v.log" 2>&1
done
bash "$here/ab.sh" "$scratch/bin" "$scratch/raw"
python3 "$here/summarize.py" "$scratch/raw" > "$scratch/raw/summary.tsv"
python3 "$here/geometry.py" "$LR5_CORPUS" > "$scratch/raw/geometry.tsv"
python3 "$here/select_geometry.py" "$scratch/raw/geometry.tsv" > "$scratch/raw/geometry-budget.tsv"
