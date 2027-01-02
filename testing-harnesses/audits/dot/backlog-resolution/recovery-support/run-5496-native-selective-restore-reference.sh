#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5496/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5477="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
printf 'fe52c5a3770d51fdefb808aeb18a7dd10b1547a103d59877e0af5833fbe23ea4  owner251/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256";sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/selective5496.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner251/zeros3.go studies/5496/reference_test.go "$build/"
patch -s "$build/zeros3.go" studies/5184/out/candidate.patch
test "$(git hash-object "$build/zeros3.go")" = 8b9de71981f50e91a2c81a8ae9190352226dd013
printf 'cd850df4fa33cf97f29895a207a5b51ed0a47f0cf51ed2e9bc0b7b20e977eb23  %s\n' "$build/zeros3.go"|sha256sum -c -
python studies/5496/hook.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = 9ba629f0860ab66e5519153fad4242986f790a76
printf '7e67caaef5a3017e1d60524c1b9bdb2c917bf937836f53a4c3bb27a61cac513b  %s\n' "$build/zeros3.go"|sha256sum -c -
set +e;(cd "$build";GOGC=90 go test -v -run '^TestNativeSelectiveRestore5496$' -timeout=20m zeros3.go reference_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
