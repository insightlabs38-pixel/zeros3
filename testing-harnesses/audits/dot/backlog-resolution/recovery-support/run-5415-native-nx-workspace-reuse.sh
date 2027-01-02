#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5415/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5414="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner259/zeros3.go)" = d73fae9053e9de0fa35dbe0f09625b228c1411e1
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256";bash studies/5398/acquire.sh
if [[ ! -f /tmp/zs-frontier5383/pages.bin ]];then
 if [[ ! -f /tmp/zs-siftsmall5313.tgz ]];then curl -fLsS --retry 2 --max-time 120 https://github.com/TileDB-Inc/TileDB-Vector-Search/releases/download/0.0.1/siftsmall.tgz -o /tmp/zs-siftsmall5313.tgz;fi
 sha256sum -c studies/5313/out/source.sha256
 bash studies/5343/acquire.sh
 if [[ ! -d /tmp/zs-netcdf5292-py || ! -f /tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc ]];then bash studies/5292/replay.sh;fi
 p=$(mktemp);cp studies/5383/out/manifest.json "$p";PYTHONPATH=/tmp/zs-netcdf5292-py python studies/5383/produce.py;cmp "$p" studies/5383/out/manifest.json;rm -f "$p"
fi
sha256sum -c studies/5409/out/fixture.sha256
if [[ ! -d /tmp/zs-netcdf5292-py || ! -f /tmp/zs-netcdf5292-originals/pydata-xarray-data-eraint_uvz.nc ]];then bash studies/5292/replay.sh;fi
p=$(mktemp);cp studies/5414/out/manifest.json "$p";PYTHONPATH=/tmp/zs-netcdf5292-py python studies/5414/produce.py;cmp "$p" studies/5414/out/manifest.json;rm -f "$p"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/nxworkspace5415.XXXXXX");trap 'cat "$out"/baseline.txt "$out"/candidate.txt "$out"/race.txt > "$out"/native-stage.txt 2>/dev/null || true; rm -rf -- "$build"' EXIT
cp owner259/zeros3.go studies/5415/reference_test.go "$build/"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNumericWorkspace(Exact|Concurrent|Costs)5415$' -timeout=20m zeros3.go reference_test.go) >"$out/baseline.txt" 2>&1
a=$?
set -e
test "$a" = 0 || { echo "$a" >"$out/native-reference.exit";exit "$a"; }
patch -s "$build/zeros3.go" studies/5415/patch.diff
test "$(git hash-object "$build/zeros3.go")" = 3f93a3c2600b35feaa90e13ae6224b0546076e08
printf 'de57acd8748a49998a49a172eae64a324a72a1e2b90a145eface0c2f74711961  %s\n' "$build/zeros3.go"|sha256sum -c -
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNumericWorkspace(Exact|Concurrent|Costs)5415$' -timeout=20m zeros3.go reference_test.go) >"$out/candidate.txt" 2>&1
b=$?
set -e
test "$b" = 0 || { echo "$b" >"$out/native-reference.exit";exit "$b"; }
grep -o 'identity pages=.*' "$out/baseline.txt" >"$out/baseline.identity"
grep -o 'identity pages=.*' "$out/candidate.txt" >"$out/candidate.identity"
cmp "$out/baseline.identity" "$out/candidate.identity"
set +e
(cd "$build";GOGC=80 go test -race -v -run '^TestNumericWorkspaceConcurrent5415$' -timeout=20m zeros3.go reference_test.go) >"$out/race.txt" 2>&1
c=$?
set -e
echo "$c" >"$out/race.exit"
test "$c" = 0 || { echo "$c" >"$out/native-reference.exit";exit "$c"; }
cp owner259/zeros3.go "$build/zeros3.go";python studies/5415/patch.py "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = 3f93a3c2600b35feaa90e13ae6224b0546076e08
printf 'replay exact engine 3f93a3c2600b35feaa90e13ae6224b0546076e08\n' >"$out/replay.txt"
echo 0 >"$out/native-reference.exit"
