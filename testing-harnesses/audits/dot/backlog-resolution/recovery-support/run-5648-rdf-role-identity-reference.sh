#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5648/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=90 ZS_RDF5648=/tmp/zs-rdf5648 ZS_RDF5648_LANG=/tmp/zs-rdf5602/rdf-n-quads/syntax
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
src=/tmp/zs-df267-review/zeros3.go
if [[ ! -f "$src" ]];then mkdir -p "$(dirname "$src")";curl -fLsS --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/cac6fc1424c16b3b4d75d2fcdbbd9c0bb7c5c643/zeros3.go -o "$src";fi
test "$(git hash-object "$src")" = 86443a3554108875f8b00ff2bc6dde3b57359b1b
printf 'e269f766b6bbcb362d64787529c699b9d8549be6d87f11454c1cf01febe0a5cb  %s\n' "$src"|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if ! sha256sum -c "$out/fixture.sha256";then
 while read -r h p;do mkdir -p "$(dirname "$p")";case "$p" in /tmp/zs-rdf5648/*) url="https://www.w3.org/2013/N-QuadsTests/$(basename "$p")";; *) url="https://raw.githubusercontent.com/w3c/rdf-tests/d50a26826f57e04c356d5c30f47fc03125d2a370/rdf/rdf12/rdf-n-quads/syntax/$(basename "$p")";; esac;curl -fLsS --max-time 60 "$url" -o "$p";done < "$out/fixture.sha256"
fi
sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/rdf5648.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp "$src" "$build/zeros3.go";cp studies/5648/reference_test.go "$build/"
set +e;(cd "$build";go test -v -run '^TestRDFRoleFirstEncounter5648$' -timeout=20m zeros3.go reference_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
