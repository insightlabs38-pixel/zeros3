#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5419/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PYPI5419="$r/fixtures/pypi4979/events.jsonl.gz" ZS_SQLITE5419="$r/fixtures/sqlite5003/base.jsonl.gz"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner259/zeros3.go)" = d73fae9053e9de0fa35dbe0f09625b228c1411e1
printf '1fa7a834dc1f0efcc67ce6dafde2d5472fd407f0e95d89e05fd421b46f013f49  owner259/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256";sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/relmerge5419.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner259/zeros3.go studies/5419/reference_test.go studies/5419/pipeline_test.go "$build/"
cp studies/5394/reference_test.go "$build/producer5394_test.go"
python studies/5419/instrument.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = 85ff92b0595c3bdc4c0c7b4da444fa947012eb6f
set +e
(cd "$build";GOGC=90 go test -v -run '^Test(ActualCachedMerge|CachedMergeNativeSort)5419$' -timeout=20m zeros3.go reference_test.go pipeline_test.go producer5394_test.go) >"$out/baseline.txt" 2>&1
a=$?
set -e
test "$a" = 0 || { echo "$a" >"$out/native-reference.exit";exit "$a"; }
cp owner259/zeros3.go "$build/zeros3.go"
patch -s "$build/zeros3.go" studies/5419/patch.diff
test "$(git hash-object "$build/zeros3.go")" = 9bb0b9976bfaabedcc22fa3c1d96629e09ced0de
printf '3afeec80067195f53a876509ec42b95f90332bb670026518ea4b1916bc7fbc7b  %s\n' "$build/zeros3.go"|sha256sum -c -
python studies/5419/instrument.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = be4b1cf8ff3c451cbd13a857c2d1fa476a4e26db
set +e
(cd "$build";GOGC=90 go test -v -run '^Test(ActualCachedMerge|CachedMergeNativeSort)5419$' -timeout=20m zeros3.go reference_test.go pipeline_test.go producer5394_test.go) >"$out/candidate.txt" 2>&1
b=$?
set -e
test "$b" = 0 || { echo "$b" >"$out/native-reference.exit";exit "$b"; }
set +e
(cd "$build";GOGC=80 ZS_MERGE_RACE5419=1 go test -race -v -run '^TestActualCachedMerge5419$' -timeout=20m zeros3.go reference_test.go pipeline_test.go producer5394_test.go) >"$out/race.txt" 2>&1
c=$?
set -e
echo "$c" >"$out/race.exit";test "$c" = 0 || { echo "$c" >"$out/native-reference.exit";exit "$c"; }
cp owner259/zeros3.go "$build/zeros3.go";python studies/5419/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = 9bb0b9976bfaabedcc22fa3c1d96629e09ced0de
printf 'replay exact engine 9bb0b9976bfaabedcc22fa3c1d96629e09ced0de\n' >"$out/replay.txt"
cat "$out/baseline.txt" "$out/candidate.txt" "$out/race.txt" >"$out/native-stage.txt"
echo 0 >"$out/native-reference.exit"
