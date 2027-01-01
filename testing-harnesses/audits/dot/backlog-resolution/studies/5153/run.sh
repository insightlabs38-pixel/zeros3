#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/../..");cd "$r"
src=${1:-/tmp/zs-parquet5120-native}
dest=${2:-/tmp/zs-parquet5153-test}
go=/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go
sha256sum -c studies/5153/out/inputs.sha256
GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=1 GOCACHE=/tmp/zs-dec31-gocache "$go" run studies/5153/native_tc.go studies/5153/reference.go "$src" "$dest" studies/5153/out/source-pins.json
