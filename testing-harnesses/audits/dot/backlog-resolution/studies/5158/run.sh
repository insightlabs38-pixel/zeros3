#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/../..");cd "$r"
sha256sum -c studies/5158/out/inputs.sha256
w=$(mktemp -d /tmp/zs-prefixhash5158.XXXXXX);trap 'rm -rf -- "$w"' EXIT
cp studies/5153/native_tc.go studies/5158/rebind_helpers.go studies/5158/hashstate.go "$w/"
GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=1 GOCACHE=/tmp/zs-dec31-gocache /workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go run "$w/native_tc.go" "$w/rebind_helpers.go" "$w/hashstate.go" "${1:-/tmp/zs-parquet5120-native}" studies/5153/out/source-pins.json
