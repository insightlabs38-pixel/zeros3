#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma809/producer-refresh.exit.tmp; mv -f ma809/producer-refresh.exit.tmp ma809/producer-refresh.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache"
for i in 806 809; do
 m=ma$i; export TMPDIR="$PWD/$m/tmp"
 test -f "$m/source/zeros3.go"
 if [ ! -f "$m/tmp/engine-before-producer-stamp.go" ]; then
  cp "$m/source/zeros3.go" "$m/tmp/engine-before-producer-stamp.go"
 fi
 (cd "$m/source";ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s) >"$m/raw/producer-regenerate.log" 2>&1
 sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$m/source/zeros3.go">"$m/tmp/source-without-stamp"
 sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$m/tmp/engine-before-producer-stamp.go">"$m/tmp/precheck-without-stamp"
 cmp "$m/tmp/source-without-stamp" "$m/tmp/precheck-without-stamp"
 (cd "$m/source";go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s) >"$m/raw/producer-identity.log" 2>&1
 if [ "$i" = 806 ]; then
  diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go "$m/source/zeros3.go" >"$m/native-zstd-ring-span.patch" || test "$?" = 1
  patchfile="$m/native-zstd-ring-span.patch"
 else
  diff -u --label a/zeros3.go --label b/zeros3.go ma806/source/zeros3.go "$m/source/zeros3.go" >"$m/owned-history-after-ma806.patch" || test "$?" = 1
  cp ma806/source/zeros3.go "$m/reconstruct/zeros3.go"
  patch --batch --fuzz=0 -s -d "$m/reconstruct" -p1 <"$m/owned-history-after-ma806.patch"
  cmp "$m/reconstruct/zeros3.go" "$m/source/zeros3.go"
  diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go "$m/source/zeros3.go" >"$m/df63-ring-owned-history.patch" || test "$?" = 1
  patchfile="$m/df63-ring-owned-history.patch"
 fi
 cp df63/zeros3.go "$m/reconstruct/zeros3.go"
 patch --batch --fuzz=0 -s -d "$m/reconstruct" -p1 <"$patchfile"
 cmp "$m/reconstruct/zeros3.go" "$m/source/zeros3.go"
 (cd "$m/source";CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o "../../$m/zeros3.amd64" zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o "../../$m/zeros3.arm64" zeros3.go) >"$m/raw/build-stamped.log" 2>&1
 sha256sum df63/zeros3.go "$m/source/zeros3.go" "$m/zeros3.amd64" "$m/zeros3.arm64" >"$m/raw/SHA256SUMS"
done
printf '0\n' >ma809/qualify.exit.tmp
mv -f ma809/qualify.exit.tmp ma809/qualify.exit
