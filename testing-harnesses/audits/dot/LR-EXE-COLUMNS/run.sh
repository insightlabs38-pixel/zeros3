#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr-exe-columns/run.exit ] && [ "$(cat lr-exe-columns/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >lr-exe-columns/run.exit.tmp; mv lr-exe-columns/run.exit.tmp lr-exe-columns/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr-exe-columns/tmp"
export MA994_GO="$d/toolchain/go/bin/go"
source64=ma879/pristine/zeros3.go
source66=df6566/pristine/zeros3.go
test "$(git hash-object "$source64")" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
sha256sum "$source64" "$source66" ma992/source/zeros3.go >lr-exe-columns/raw/source-pins.txt
dest="$PWD/lr-exe-columns/data"
for lane in df64 df66 ma992;do
 if [ ! -s "$dest/$lane-linux" ];then
  case "$lane" in df64) source=$source64;; df66) source=$source66;; ma992) source=ma992/source/zeros3.go;; esac
  (cd "$(dirname "$source")";CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o "$dest/$lane-linux.pending" zeros3.go)
  mv "$dest/$lane-linux.pending" "$dest/$lane-linux"
 fi
done > lr-exe-columns/raw/release-builds.log 2>&1
sha256sum "$dest"/*-linux >lr-exe-columns/raw/fixture-pins.txt
cp ma879/pristine/*_test.go lr-exe-columns/src/
cp df6566/pristine/{go.mod,*_test.go,zeros3.go} lr-exe-columns/src/
gofmt -w lr-exe-columns/src/lr_exe_columns_test.go
# Run the already compiled test binary with a probe-only go build shim in PATH.
binary="$PWD/lr-exe-columns/tmp/columns.test"
shim="$PWD/ma994/tools"
chmod u+x "$shim/go"
(cd lr-exe-columns/src;go test -c -o "$binary"; PATH="$shim:$PATH" "$binary" -test.short -test.v -test.run '^TestLRExeColumns$' -test.count=1 -test.timeout=270s)>lr-exe-columns/raw/model.log 2>&1
! grep -q '^--- SKIP:' lr-exe-columns/raw/model.log
