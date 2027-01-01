#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_GO_ROOT="$base/zs-dot.xdz0Ui/toolchain/go" ZS_GO1275_ROOT=/tmp/zs-go1275/go ZS_OUT5180="$r/studies/5180/out"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5180/out
test "$(cat studies/5171/out/qualification.exit)" = 0
if ! test -f replay5141/zeros3.go;then mkdir -p replay5141;cp owner247/zeros3.go replay5141/zeros3.go;(cd replay5141;patch --fuzz=0 -p1 < ../studies/5141/out/candidate.patch);fi
test "$(git hash-object replay5141/zeros3.go)" = 7c384b52bbbc49550602dde879e97b9899482a2f
if ! test -f replay5171/zeros3.go;then mkdir -p replay5171;cp replay5141/zeros3.go replay5171/zeros3.go;(cd replay5171;patch --fuzz=0 -p1 < ../studies/5171/out/candidate.patch);fi
test "$(git hash-object replay5171/zeros3.go)" = be4b74189e6346e6ba6d191fbd1f6e3bc2eb9658
sha256sum -c "$out/inputs.sha256"
test "$(go version)" = 'go version go1.27.0 linux/amd64'
if ! test -x "$ZS_GO1275_ROOT/bin/go";then
 mkdir -p /tmp/zs-go1275
 z=$(mktemp /tmp/go1275.XXXXXX.tar.gz);trap 'rm -f -- "$z"' EXIT
 curl --fail --location --retry 2 --max-time 180 -sS https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o "$z"
 printf '174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  %s\n' "$z"|sha256sum -c -
 test "$(stat -c%s "$z")" = 70771336
 tar -xzf "$z" -C /tmp/zs-go1275
 rm -f "$z";trap - EXIT
fi
test "$("$ZS_GO1275_ROOT/bin/go" version)" = 'go version go1.27.5 linux/amd64'
if ! test -f "$out/native-reference.exit";then
 if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
 w=$(mktemp -d "$TMPDIR/nativeinventory5180.XXXXXX");trap 'rm -rf -- "$w"' EXIT
 cp replay5171/zeros3.go owner_helpers1467_test.go studies/5180/reference_test.go "$w/"
 go version >"$out/go-version.txt"
 set +e;(cd "$w";go test -v -timeout 30m -run '^TestNativeGoInventory5180$' *.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt";rc=$?;echo "$rc" >"$out/native-reference.exit";set -e;test "$rc" = 0
fi
test "$(cat "$out/native-reference.exit")" = 0
if ! test -f "$out/external.exit";then
 set +e;python studies/5180/verify.py "$out" studies/5179/reference.py >"$out/external.jsonl" 2>"$out/external-error.txt";rc=$?;echo "$rc" >"$out/external.exit";exit "$rc"
fi
exit "$(cat "$out/external.exit")"
