#!/usr/bin/env bash
set -euo pipefail
if [[ $# != 7 ]];then echo "usage: qualify-rc.sh OWNER_GO GUARD HELPERS REGRESSION RC_GO RC_CACHE OUT";exit 2;fi
base=$(realpath "$1");guard=$(realpath "$2");helpers=$(realpath "$3");reg=$(realpath "$4");rc=$(realpath "$5");cache="$6";mkdir -p "$cache" "$7";out=$(realpath "$7")
[[ "$(git hash-object "$base")" == e68faa8b5e37c816c6b4fdae4d019df7b51361c5 ]] || exit 2
work=$(mktemp -d "${TMPDIR:-/tmp}/zeros3-rc.XXXXXX");trap 'rm -rf -- "$work"' EXIT
cp "$base" "$work/zeros3.go";cp "$guard" "$work/producer_guard_test.go";cp "$helpers" "$work/owner_helpers_test.go";cp "$reg" "$work/regression_test.go";mkdir "$work/tmp"
export GOTOOLCHAIN=local GOPROXY=off GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=2 GOGC=35 GOTMPDIR="$work/tmp" GOCACHE="$cache"
"$rc" version > "$out/go-version.txt";sha256sum "$base" "$guard" "$helpers" "$reg" "$rc" > "$out/inputs.sha256"
cd "$work"
run(){ local phase=$1;shift;set +e;"$@" > "$out/$phase.txt" 2>&1;local status=$?;set -e;echo "$status" > "$out/$phase.exit";return "$status";}
if ! run build "$rc" test -c -o "$work/test" *.go; then echo 1 > "$out/qualification.exit";exit 1;fi
if ! run panel env GOGC=90 "$work/test" -test.run '^TestBacklogActualImmutableArrayCache2346$|^TestDF45ProducerIdentity$' -test.v -test.timeout=15m;then echo 1 > "$out/qualification.exit";exit 1;fi
grep -q '^--- PASS: TestDF45ProducerIdentity ' "$out/panel.txt" && grep -q '^--- PASS: TestBacklogActualImmutableArrayCache2346 ' "$out/panel.txt" || { echo 125 > "$out/qualification.exit";exit 125;}
echo 0 > "$out/qualification.exit"
