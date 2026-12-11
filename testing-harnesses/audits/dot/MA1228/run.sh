#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1800 9
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$buildtmp" GOFLAGS="-p=1 -buildvcs=false"
sha256sum -c lr430/raw/archives.sha256
sha256sum -c lr442/raw/archives.sha256
sha256sum -c ma1171/raw/archives.sha256
go run ma1228/prepare.go lr430/inputs/curl-8.14.1.tar.gz lr442/inputs/pingora-0.6.0.tar.gz ma1171/inputs/sqlite-autoconf-3550000.tar.gz
printf '0\n' >ma1228/run.exit
