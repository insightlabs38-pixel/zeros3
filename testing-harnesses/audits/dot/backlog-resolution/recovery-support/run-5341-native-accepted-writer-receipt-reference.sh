#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5341/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -f owner251/zeros3.go ]];then mkdir -p owner251;curl -fsSL --retry 2 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/7498f738db0ae013e84d3e32864b54b44660912d/zeros3.go -o owner251/zeros3.go;fi
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
test "$(cat studies/5300/out/qualification.exit)" = 0
mkdir -p owner5300
if [[ ! -f owner5300/zeros3.go ]];then cp owner251/zeros3.go owner5300/zeros3.go;(cd owner5300;patch --fuzz=0 -p1 <"$r/studies/5300/out/candidate.patch");fi
test "$(git hash-object owner5300/zeros3.go)" = 8abd62e91fcdb9651e625af62d136728a67a58e4
printf '30ef9088cc51a805d2dcde68851084eefd27781119292efd527b2e0d328c7f0a  owner5300/zeros3.go\n'|sha256sum -c -

tool=/tmp/zs-go1275
if [[ ! -x "$tool/go/bin/go" ]];then
 mkdir -p "$tool";z=$(mktemp /tmp/go1275.XXXXXX.tar.gz);trap 'rm -f -- "$z"' EXIT
 curl --fail --location --retry 2 --max-time 180 -sS https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o "$z"
 printf '174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  %s\n' "$z"|sha256sum -c -
 test "$(stat -c%s "$z")" = 70771336;tar -xzf "$z" -C "$tool";rm -f "$z";trap - EXIT
fi
export PATH="$tool/go/bin:$PATH";test "$(go version)" = "go version go1.27.5 linux/amd64";sha256sum -c "$out/inputs-preflight.sha256"
bash studies/5288/build-official.sh >"$out/official-build.txt" 2>&1
if ! python -c 'import zstandard;assert zstandard.__version__=="0.25.0"';then python -m pip install --no-cache-dir --target /tmp/zs-zstd5288-py zstandard==0.25.0;export PYTHONPATH="/tmp/zs-zstd5288-py${PYTHONPATH:+:$PYTHONPATH}";fi
build=$(mktemp -d "$TMPDIR/seek-reuse5341.XXXXXX");trap 'rm -rf -- "$build"' EXIT
export ZS_SOURCE5288="$build/sources" ZS_OUTPUT5288="$build/encoded"
python studies/5288/source.py "$ZS_SOURCE5288" >"$out/source-restore.json";mkdir "$ZS_OUTPUT5288"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
cp owner5300/zeros3.go studies/5341/reference_test.go studies/5341/proof_writer_test.go "$build/"
go version >"$out/go-version.txt"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestAcceptedWriterReceipt5341$' -timeout=15m zeros3.go reference_test.go proof_writer_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-stage.exit";if [[ "$rc" != 0 ]];then echo "$rc" >"$out/native-reference.exit";exit "$rc";fi
cp "$ZS_OUTPUT5288/reuse.json" "$out/native-raw.json"
set +e
python studies/5322/verify.py "$ZS_OUTPUT5288" "$ZS_SOURCE5288" >"$out/external.json" 2>"$out/external-error.txt"
rc=$?;set -e;echo "$rc" >"$out/external.exit";echo "$rc" >"$out/native-reference.exit";exit "$rc"
