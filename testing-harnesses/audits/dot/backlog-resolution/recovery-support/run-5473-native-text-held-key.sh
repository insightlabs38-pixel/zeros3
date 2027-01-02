#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5473/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PYPI5473="$r/fixtures/pypi4979/events.jsonl.gz" ZS_PYPI5444="$r/fixtures/pypi4979/events.jsonl.gz" ZS_CANDIDATE5444=1
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner259/zeros3.go)" = d73fae9053e9de0fa35dbe0f09625b228c1411e1
printf '1fa7a834dc1f0efcc67ce6dafde2d5472fd407f0e95d89e05fd421b46f013f49  owner259/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256";sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/textheld5473.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner259/zeros3.go studies/5473/reference_test.go "$build/";cp studies/5444/reference_test.go "$build/integer5444_test.go"
patch -s "$build/zeros3.go" studies/5473/patch.diff
test "$(git hash-object "$build/zeros3.go")" = 134ba0788f24239b3b8dec1e617e949466db796d
printf 'b19707ad8987426b9faab5bf9214f61250599aa9c84c7a84c80becb29094b941  %s\n' "$build/zeros3.go"|sha256sum -c -
set +e
(cd "$build";GOGC=90 ZS_CANDIDATE5473=1 go test -v -run '^Test(NativeTextHeldKey5473|ActualNativeJoinPredicate5444)$' -timeout=20m zeros3.go reference_test.go integer5444_test.go) >"$out/candidate.txt" 2>&1
b=$?
set -e
test "$b" = 0 || { echo "$b" >"$out/native-reference.exit";exit "$b"; }
grep 'case layout\|case control' "$out/candidate.txt" | sed -E 's/^.*case /case /' > "$out/integer.identity"
if ! cmp studies/5444/out/baseline.identity "$out/integer.identity"; then echo 1 >"$out/native-reference.exit";exit 1;fi
set +e
(cd "$build";GOGC=80 ZS_CANDIDATE5473=1 go test -race -v -run '^Test(NativeTextHeldKey5473|ActualNativeJoinPredicate5444)$' -timeout=20m zeros3.go reference_test.go integer5444_test.go) >"$out/race.txt" 2>&1
c=$?
set -e
echo "$c" >"$out/race.exit";test "$c" = 0 || { echo "$c" >"$out/native-reference.exit";exit "$c"; }
cp owner259/zeros3.go "$build/zeros3.go";python studies/5473/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = 134ba0788f24239b3b8dec1e617e949466db796d
printf 'replay exact engine 134ba0788f24239b3b8dec1e617e949466db796d\n' >"$out/replay.txt"
cat "$out/candidate.txt" "$out/race.txt" >"$out/native-stage.txt"
echo 0 >"$out/native-reference.exit"
