#!/usr/bin/env bash
# Usage: bash LR22/code/run.sh CLEAN_DF37_ROOT ZEROS3_GIT REDIS_GIT JQ_GIT OUTPUT
set -euo pipefail
a=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
prev=$(cd "$a/../LR21" && pwd)
src=$(realpath "$1"); zero=$(realpath "$2"); redis=$(realpath "$3"); jq=$(realpath "$4")
mkdir -p "$5"; out=$(realpath "$5")
mkdir -p "$out/native-tmp"; export TMPDIR="$out/native-tmp" GOMAXPROCS=4
findmnt -no FSTYPE -T "$TMPDIR" > "$out/filesystem.log"
stat -f -c 'type=%T fundamental_block_size=%S block_size=%s' "$TMPDIR" >> "$out/filesystem.log"
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
test "$(sha256sum "$src/zeros3.go" | cut -d ' ' -f1)" = 24a0756aa5f1af7bba90a06d34e568363ca84052a280a5da12542ac1ceabdad1
cp "$src"/{go.mod,*.go} "$w/"
for p in testing-harnesses/{i1b-codecs,b2-seek,z3/zstdz3/testdata}; do
  if test -e "$src/$p"; then mkdir -p "$w/$(dirname "$p")"; cp -a "$src/$p" "$w/$p"; fi
done
cp "$prev/code/lr21_test.go" "$w/lr22_common_test.go"
cp "$prev/code/resection_test.go" "$w/lr22_resection_test.go"
for f in cleanup budget retention; do cp "$a/code/${f}_test.go" "$w/lr22_${f}_test.go"; done
for name in zeros3 redis jq; do mkdir -p "$w/trees/$name"; done
(cd "$w/trees/zeros3"; python3 "$prev/code/prepare.py" "$zero" d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356 dev 35 160)
(cd "$w/trees/redis"; python3 "$prev/code/prepare.py" "$redis" ff28c55fcc15a84016b2e5571713406d09b8fc01 holdout 0 130)
(cd "$w/trees/jq"; python3 "$prev/code/prepare.py" "$jq" 2b0e51cfb1cc8b6608c0caf4aab299944317a99f holdout 0 130)
cmp "$w/trees/jq/fixtures/holdout/receipts.tsv" "$a/fixtures/jq-receipts.tsv"
cd "$w"
go test -c -o native.test
for name in zeros3 redis jq; do
  export LR21_FIXTURES="$w/trees/$name/fixtures"
  part=holdout; if [[ "$name" == zeros3 ]]; then part=dev; fi; export LR21_CORPUS="$part"
  case "$name" in zeros3) tape=bridge-dev;; redis) tape=bridge-holdout;; jq) tape=jq;; esac
  ./native.test -test.run '^TestLR22Cleanup$' -test.v > "$out/$tape.log" 2>&1
  ./native.test -test.run '^TestLR22OnlineBudget$' -test.v > "$out/online-$name.log" 2>&1
  for n in 2 3 4; do
    ./native.test -test.run '^TestLR22Cleanup$/threshold50' -test.v > "$out/repeat-$name-$n.log" 2>&1
  done
done
go test -race -c -o race.test
./race.test -test.run '^TestLR22(Cleanup|OnlineBudget|SnapshotOwner)$' -test.v > "$out/race-jq.log" 2>&1
go build -o standalone zeros3.go
python3 "$a/code/summarize.py" "$out" > "$out/results.tsv"
