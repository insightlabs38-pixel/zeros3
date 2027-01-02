#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5426/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5422="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner259/zeros3.go)" = d73fae9053e9de0fa35dbe0f09625b228c1411e1
printf '1fa7a834dc1f0efcc67ce6dafde2d5472fd407f0e95d89e05fd421b46f013f49  owner259/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256";sha256sum -c "$out/fixture.sha256"
p=$(mktemp);cp studies/5422/out/manifest.json "$p";python studies/5422/produce.py;cmp "$p" studies/5422/out/manifest.json;rm -f "$p"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/relhashproduction5426.XXXXXX");trap 'rm -rf -- "$build"' EXIT
p=$(mktemp);cp studies/5426/out/manifest.json "$p";python studies/5426/produce.py;cmp "$p" studies/5426/out/manifest.json;rm -f "$p"
cp owner259/zeros3.go studies/5426/direct_test.go studies/5426/sql_test.go "$build/"
cp studies/5422/reference_test.go "$build/producer5422_test.go"
python studies/5426/instrument.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = f7e5b5a64f9ea527ef794f88d8220ef1a3be9bdb
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNativeDictionary(GroupDirect|TableSQL)5426$' -timeout=20m zeros3.go direct_test.go sql_test.go producer5422_test.go) >"$out/baseline.txt" 2>&1
a=$?
set -e
test "$a" = 0 || { echo "$a" >"$out/native-reference.exit";exit "$a"; }
cp owner259/zeros3.go "$build/zeros3.go";patch -s "$build/zeros3.go" studies/5426/patch.diff
test "$(git hash-object "$build/zeros3.go")" = 592e48775a57a2205d448491aba5e9eabf4358d5
printf 'f29b638bbea7025ac4529bf851bd31dcba92b4b46739c4931f979e33c2491dfa  %s\n' "$build/zeros3.go"|sha256sum -c -
python studies/5426/instrument.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = a3b3d6ebacd2119b6f4a350c40f2f6491b7f69c4
cp studies/5426/candidate_controls_test.go "$build/"
set +e
(cd "$build";GOGC=90 ZS_CANDIDATE5426=1 go test -v -run '^TestNativeDictionary(GroupDirect|TableSQL|MemoEviction)5426$' -timeout=20m zeros3.go direct_test.go sql_test.go producer5422_test.go candidate_controls_test.go) >"$out/candidate.txt" 2>&1
b=$?
set -e
test "$b" = 0 || { echo "$b" >"$out/native-reference.exit";exit "$b"; }
grep -o 'distinct table.*' "$out/baseline.txt" >"$out/baseline-distinct.txt";grep -o 'distinct table.*' "$out/candidate.txt" >"$out/candidate-distinct.txt";cmp "$out/baseline-distinct.txt" "$out/candidate-distinct.txt"
set +e
(cd "$build";GOGC=80 ZS_CANDIDATE5426=1 ZS_RACE5426=1 go test -race -v -run '^TestNativeDictionary(GroupDirect|TableSQL|MemoEviction)5426$' -timeout=20m zeros3.go direct_test.go sql_test.go producer5422_test.go candidate_controls_test.go) >"$out/race.txt" 2>&1
c=$?
set -e
echo "$c" >"$out/race.exit";test "$c" = 0 || { echo "$c" >"$out/native-reference.exit";exit "$c"; }
cp owner259/zeros3.go "$build/zeros3.go";python studies/5426/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = 592e48775a57a2205d448491aba5e9eabf4358d5
printf 'replay exact engine 592e48775a57a2205d448491aba5e9eabf4358d5\n' >"$out/replay.txt"
cat "$out/baseline.txt" "$out/candidate.txt" "$out/race.txt" >"$out/native-stage.txt"
echo 0 >"$out/native-reference.exit"
